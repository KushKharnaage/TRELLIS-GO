package consumption

// DataProcessor is a "god" interface with multiple responsibilities.
type DataProcessor interface {
	Validate()
	Process()
	Save()
	Log()
}

// ProcessData only calls Validate and Process, ignoring Save and Log.
// want +1 "function \"ProcessData\" accepts interface \"dp\" but only uses 2 of its 4 methods"
func ProcessData(dp DataProcessor) {
	dp.Validate()
	dp.Process()
	// dp.Save() and dp.Log() are never called here!
}

// SaveData uses all methods, so it should NOT be flagged.
func SaveData(dp DataProcessor) {
	dp.Validate()
	dp.Process()
	dp.Save()
	dp.Log()
}

// MinimalInterface has only 1 method. Even if a function doesn't use it
// (which is weird, but possible), we don't flag it because it's already minimal.
type MinimalInterface interface {
	Run()
}

func DoSomething(m MinimalInterface) {
	// Intentionally not calling m.Run() - should not trigger analyzer
}
