package ignoredirs

func TestIgnoredDownFuncRef() {
	DummyIgnoredFunc()
}

func DummyIgnoredFunc() {}

func TestIgnoredUpFuncRef() {
	DummyIgnoredFunc()
}
