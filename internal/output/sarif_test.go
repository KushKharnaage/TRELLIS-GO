package output

import "testing"

func TestMakeRelativePath(t *testing.T) {
	tests := []struct {
		name          string
		file          string
		interfacePath string
		modulePath    string
		want          string
	}{
		{
			name:          "nested package",
			file:          "processor.go",
			interfacePath: "github.com/example/app/internal/processor.DataProcessor",
			modulePath:    "github.com/example/app",
			want:          "internal/processor/processor.go",
		},
		{
			name:          "module root package",
			file:          "main.go",
			interfacePath: "github.com/example/app.Application",
			modulePath:    "github.com/example/app",
			want:          "main.go",
		},
		{
			name:          "package outside module prefix",
			file:          "client.go",
			interfacePath: "github.com/example/application/client.Client",
			modulePath:    "github.com/example/app",
			want:          "github.com/example/application/client/client.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := makeRelativePath(tt.file, tt.interfacePath, tt.modulePath); got != tt.want {
				t.Errorf("makeRelativePath() = %q, want %q", got, tt.want)
			}
		})
	}
}
