package defaultdirs

type TestRefUpConstraintType int

func TestRefUpToConstraintType[T TestRefUpConstraintType]() {} // want "type reference TestRefUpConstraintType is after definition"
