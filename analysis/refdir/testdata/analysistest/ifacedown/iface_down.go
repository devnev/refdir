package ifacedown

func IfaceDownTotal(shapes []IfaceDownShape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

type IfaceDownShape interface {
	Area() float64
}

type IfaceDownOther interface {
	Down() int
}

var IfaceDownOtherV IfaceDownOther // want "iface reference IfaceDownOther is after definition"
