package topology_test

import (
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"github.com/yourusername/go-trellis/internal/loader"
	"github.com/yourusername/go-trellis/internal/topology"
)

func TestCollect(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	testdataDir := filepath.Join(filepath.Dir(thisFile), "testdata", "src")

	mod, err := loader.Load(loader.Config{
		Dir:      filepath.Join(testdataDir, "multimodule"),
		Patterns: []string{"./..."},
	})
	if err != nil {
		t.Fatalf("loader.Load: %v", err)
	}

	if len(mod.Packages) != 4 {
		t.Fatalf("expected 4 packages, got %d", len(mod.Packages))
	}
	if len(mod.TestPackages) != 1 {
		t.Fatalf("expected 1 test package variant, got %d", len(mod.TestPackages))
	}

	report, err := topology.Collect(mod)
	if err != nil {
		t.Fatalf("topology.Collect: %v", err)
	}

	// Reader is also discovered as its own interface, while GenericRepo is skipped.
	if len(report.Interfaces) != 3 {
		t.Fatalf("expected 3 interfaces, got %d", len(report.Interfaces))
	}

	var ifaceDecl *topology.InterfaceDecl
	interfacesByName := make(map[string]*topology.InterfaceDecl)
	for _, decl := range report.Interfaces {
		interfacesByName[decl.Name] = decl
		if decl.Name == "DataProcessor" {
			ifaceDecl = decl
		}
	}
	if ifaceDecl == nil {
		t.Fatal("DataProcessor interface was not discovered")
	}

	if ifaceDecl.Name != "DataProcessor" {
		t.Errorf("expected interface name DataProcessor, got %s", ifaceDecl.Name)
	}

	expectedMethods := []string{"Log", "Process", "Save", "Validate"}
	if len(ifaceDecl.Methods) != len(expectedMethods) {
		t.Errorf("expected %d methods, got %d", len(expectedMethods), len(ifaceDecl.Methods))
	}

	// Verify we found the implementation
	if len(ifaceDecl.Implementations) != 1 {
		t.Errorf("expected 1 implementation, got %d", len(ifaceDecl.Implementations))
	} else if ifaceDecl.Implementations[0].TypeName != "Impl" {
		t.Errorf("expected implementation Impl, got %s", ifaceDecl.Implementations[0].TypeName)
	}

	// Verify usages
	// Expected:
	// - user.CreateUser: Validate, Save
	// - admin.RunBatch: Process, Log
	// - orphan.DoNothing: (none)
	if len(report.Usages) != 8 {
		t.Errorf("expected 8 usages, got %d", len(report.Usages))
		for _, u := range report.Usages {
			t.Logf("  %s.%s called %s", u.CallerPkg, u.CallerFunc, u.MethodName)
		}
	}

	readWriter := interfacesByName["ReadWriter"]
	if readWriter == nil {
		t.Fatal("ReadWriter interface was not discovered")
	}
	if len(readWriter.EmbeddedInterfaces) != 1 || readWriter.EmbeddedInterfaces[0] != "Reader" {
		t.Errorf("ReadWriter embedded interfaces: expected [Reader], got %v", readWriter.EmbeddedInterfaces)
	}
	if len(readWriter.Methods) != 2 || readWriter.Methods[0] != "Read" || readWriter.Methods[1] != "Write" {
		t.Errorf("ReadWriter methods: expected [Read Write], got %v", readWriter.Methods)
	}
	if genericRepo := interfacesByName["GenericRepo"]; genericRepo != nil {
		t.Error("GenericRepo should be skipped")
	}

	// Group usages by caller
	byCaller := make(map[string][]string)
	testUsageCount := 0
	for _, u := range report.Usages {
		key := u.CallerPkg + "." + u.CallerFunc
		byCaller[key] = append(byCaller[key], u.MethodName)
		if u.CallerFunc == "TestDataProcessor" {
			testUsageCount++
			if !u.IsTestFile {
				t.Errorf("test usage in %s was not marked as a test file", u.CallerFile)
			}
		}
	}
	if testUsageCount != 2 {
		t.Errorf("expected 2 test-file usages, got %d", testUsageCount)
	}

	// Verify user.CreateUser uses Validate and Save
	userMethods := byCaller["multimodule/user.CreateUser"]
	sort.Strings(userMethods)
	if len(userMethods) != 2 || userMethods[0] != "Save" || userMethods[1] != "Validate" {
		t.Errorf("user.CreateUser: expected [Save Validate], got %v", userMethods)
	}

	// Verify admin.RunBatch uses Process and Log
	adminMethods := byCaller["multimodule/admin.RunBatch"]
	sort.Strings(adminMethods)
	if len(adminMethods) != 2 || adminMethods[0] != "Log" || adminMethods[1] != "Process" {
		t.Errorf("admin.RunBatch: expected [Log Process], got %v", adminMethods)
	}

	// Verify orphan.DoNothing has no usages (it shouldn't appear in the map)
	if _, exists := byCaller["multimodule/orphan.DoNothing"]; exists {
		t.Errorf("orphan.DoNothing should have no usages")
	}

	rwMethods := byCaller["multimodule/user.UseRW"]
	sort.Strings(rwMethods)
	if len(rwMethods) != 2 || rwMethods[0] != "Read" || rwMethods[1] != "Write" {
		t.Errorf("user.UseRW: expected [Read Write], got %v", rwMethods)
	}

	testMethods := byCaller["multimodule/processor.TestDataProcessor"]
	sort.Strings(testMethods)
	if len(testMethods) != 2 || testMethods[0] != "Process" || testMethods[1] != "Validate" {
		t.Errorf("processor.TestDataProcessor: expected [Process Validate], got %v", testMethods)
	}
}
