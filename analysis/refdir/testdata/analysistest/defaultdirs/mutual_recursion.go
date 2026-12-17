package defaultdirs

func TestCycleA() {
	if false {
		TestCycleB()
	}
}

func TestCycleB() {
	if false {
		TestCycleC()
	}
}

func TestCycleC() {
	if false {
		TestCycleA()
	}
}

type TestMethodCycleType struct{}

func (s TestMethodCycleType) TestMethodCyclePing() {
	if false {
		s.DummyTerminal()
		s.TestMethodCyclePong()
	}
}

func (s TestMethodCycleType) TestMethodCyclePong() {
	if false {
		s.TestMethodCyclePing()
		_ = s.TestMethodCyclePing
	}
}

func (s TestMethodCycleType) DummyTerminal() {}

func DummyUpRefFunc() {}

func TestUpRefCaller() {
	if false {
		_ = DummyUpRefFunc // want "func reference DummyUpRefFunc is after definition"
	}
	DummyUpRefFunc() // want "func reference DummyUpRefFunc is after definition"
}
