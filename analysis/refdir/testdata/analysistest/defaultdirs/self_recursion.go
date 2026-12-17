package defaultdirs

func TestSelfRecursiveFunc() {
	if false {
		TestSelfRecursiveFunc()
	}
}

func TestSelfRecursiveFuncValue() {
	if false {
		_ = TestSelfRecursiveFuncValue
	}
}

func TestSelfRecursiveClosure() {
	if false {
		_ = func() { TestSelfRecursiveClosure() }
	}
}

func TestSelfRecursiveGeneric[T int | float64]() {
	if false {
		TestSelfRecursiveGeneric[T]()
	}
}

type TestSelfRecursiveType struct{}

func (s TestSelfRecursiveType) TestSelfRecursiveMethod() {
	if false {
		s.DummyLeaf()
		s.TestSelfRecursiveMethod()
		_ = s.TestSelfRecursiveMethod
	}
}

func (s TestSelfRecursiveType) DummyLeaf() {}
