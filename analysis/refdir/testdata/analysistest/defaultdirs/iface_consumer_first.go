package defaultdirs

func IfaceConsumerTotal(shapes []IfaceConsumerShape) float64 { // want "iface reference IfaceConsumerShape is before definition"
	total := 0.0
	for _, s := range shapes {
		total += s.Area() // want "iface reference Area is before definition"
	}
	return total
}

func IfaceConsumerGeneric[T IfaceConsumerConstraint]() {} // want "iface reference IfaceConsumerConstraint is before definition"

type IfaceConsumerShape interface {
	Area() float64
}

type IfaceConsumerConstraint interface{}
