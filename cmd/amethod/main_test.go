package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCountBracketsInLine(t *testing.T) {
	tests := []struct {
		name               string
		line               string
		inMultiLineComment bool
		wantCount          int
		wantCommentState   bool
	}{
		{
			name:               "simple opening bracket",
			line:               "func foo() {",
			inMultiLineComment: false,
			wantCount:          1,
			wantCommentState:   false,
		},
		{
			name:               "simple closing bracket",
			line:               "}",
			inMultiLineComment: false,
			wantCount:          -1,
			wantCommentState:   false,
		},
		{
			name:               "balanced brackets",
			line:               "if (x) { return; }",
			inMultiLineComment: false,
			wantCount:          0,
			wantCommentState:   false,
		},
		{
			name:               "brackets in string literal",
			line:               `String s = "{ not a bracket }";`,
			inMultiLineComment: false,
			wantCount:          0,
			wantCommentState:   false,
		},
		{
			name:               "brackets in single quotes",
			line:               `char c = '{';`,
			inMultiLineComment: false,
			wantCount:          0,
			wantCommentState:   false,
		},
		{
			name:               "brackets after single-line comment",
			line:               "// this is a comment { }",
			inMultiLineComment: false,
			wantCount:          0,
			wantCommentState:   false,
		},
		{
			name:               "bracket before single-line comment",
			line:               "{ // comment",
			inMultiLineComment: false,
			wantCount:          1,
			wantCommentState:   false,
		},
		{
			name:               "multi-line comment start",
			line:               "/* comment { */",
			inMultiLineComment: false,
			wantCount:          0,
			wantCommentState:   false,
		},
		{
			name:               "multi-line comment start without end",
			line:               "/* comment {",
			inMultiLineComment: false,
			wantCount:          0,
			wantCommentState:   true,
		},
		{
			name:               "inside multi-line comment",
			line:               "{ bracket inside comment }",
			inMultiLineComment: true,
			wantCount:          0,
			wantCommentState:   true,
		},
		{
			name:               "multi-line comment end",
			line:               "} end comment */",
			inMultiLineComment: true,
			wantCount:          0,
			wantCommentState:   false,
		},
		{
			name:               "escaped quote in string",
			line:               `String s = "escaped \" quote {";`,
			inMultiLineComment: false,
			wantCount:          0,
			wantCommentState:   false,
		},
		{
			name:               "multiple brackets",
			line:               "{{ nested }}",
			inMultiLineComment: false,
			wantCount:          0,
			wantCommentState:   false,
		},
		{
			name:               "empty line",
			line:               "",
			inMultiLineComment: false,
			wantCount:          0,
			wantCommentState:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inComment := tt.inMultiLineComment
			got := countBracketsInLine(tt.line, &inComment)
			if got != tt.wantCount {
				t.Errorf("countBracketsInLine() count = %v, want %v", got, tt.wantCount)
			}
			if inComment != tt.wantCommentState {
				t.Errorf("countBracketsInLine() comment state = %v, want %v", inComment, tt.wantCommentState)
			}
		})
	}
}

func TestExtractMethod(t *testing.T) {
	// Create a temporary directory for test files
	tmpDir := t.TempDir()

	tests := []struct {
		name         string
		fileContent  string
		methodName   string
		wantContains []string
		wantErr      bool
	}{
		{
			name: "simple Go function",
			fileContent: `package main

func helper() string {
	return "helper"
}

func targetMethod() {
	x := 1
	y := 2
	sum := x + y
}

func another() {
	// not this one
}
`,
			methodName: "targetMethod",
			wantContains: []string{
				"func targetMethod()",
				"x := 1",
				"y := 2",
				"sum := x + y",
			},
			wantErr: false,
		},
		{
			name: "Java method with brackets in string",
			fileContent: `public class Example {
    public void otherMethod() {
        System.out.println("not this");
    }

    public void processData() {
        String json = "{ \"key\": \"value\" }";
        System.out.println(json);
    }

    public void yetAnother() {
        // skip
    }
}
`,
			methodName: "processData",
			wantContains: []string{
				"public void processData()",
				`String json = "{ \"key\": \"value\" }";`,
				"System.out.println(json);",
			},
			wantErr: false,
		},
		{
			name: "Apex method with brackets in multi-line comment",
			fileContent: `public class ApexClass {
    public void setup() {
        // setup code
    }

    public void complexMethod() {
        /* This is a comment with brackets { }
           that spans multiple lines
           { more brackets } */
        Integer x = 5;
        if (x > 0) {
            System.debug('positive');
        }
    }

    public void teardown() {
        // cleanup
    }
}
`,
			methodName: "complexMethod",
			wantContains: []string{
				"public void complexMethod()",
				"/* This is a comment with brackets { }",
				"Integer x = 5;",
				"if (x > 0) {",
				"System.debug('positive');",
			},
			wantErr: false,
		},
		{
			name: "single-line method",
			fileContent: `public class FastClass {
    public void slow() {
        doWork();
    }

    public void fast() {}

    public void medium() {
        doSomething();
    }
}
`,
			methodName: "fast",
			wantContains: []string{
				"public void fast() {}",
			},
			wantErr: false,
		},
		{
			name: "method not found",
			fileContent: `public class Example {
    public void existingMethod() {
        System.out.println("exists");
    }
}
`,
			methodName:   "nonExistentMethod",
			wantContains: nil,
			wantErr:      true,
		},
		{
			name: "nested brackets",
			fileContent: `func outer() {
	if true {
		for i := 0; i < 10; i++ {
			fmt.Println(i)
		}
	}
}
`,
			methodName: "outer",
			wantContains: []string{
				"func outer()",
				"if true {",
				"for i := 0; i < 10; i++ {",
				"fmt.Println(i)",
			},
			wantErr: false,
		},
		{
			name: "method with comment before signature",
			fileContent: `// This is a helper function
// that does something useful
func helperFunc() {
	doWork()
}
`,
			methodName: "helperFunc",
			wantContains: []string{
				"func helperFunc()",
				"doWork()",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a temporary file with the test content
			tmpFile := filepath.Join(tmpDir, tt.name+".txt")
			err := os.WriteFile(tmpFile, []byte(tt.fileContent), 0644)
			if err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			// Extract the method
			got, err := extractMethod(tmpFile, tt.methodName)

			// Check error expectation
			if (err != nil) != tt.wantErr {
				t.Errorf("extractMethod() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// If we expected an error, we're done
			if tt.wantErr {
				return
			}

			// Check that all expected strings are present
			for _, want := range tt.wantContains {
				if !strings.Contains(got, want) {
					t.Errorf("extractMethod() output missing expected string:\nwant: %q\ngot: %q", want, got)
				}
			}

			// Verify the extracted code doesn't contain methods we didn't want
			if tt.name == "simple Go function" {
				if strings.Contains(got, "func helper()") || strings.Contains(got, "func another()") {
					t.Errorf("extractMethod() included unwanted methods")
				}
			}
		})
	}
}
