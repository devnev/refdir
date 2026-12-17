package defaultdirs

type IfaceHeadlineShape interface {
	Area() float64
}

func IfaceHeadlineTotalArea(shapes []IfaceHeadlineShape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func IfaceHeadlineMethodValue(s IfaceHeadlineShape) func() float64 {
	return s.Area
}

var IfaceHeadlineAreaOf = IfaceHeadlineShape.Area

type IfaceHeadlineNumber interface {
	~int | ~float64
}

func IfaceHeadlineSum[T IfaceHeadlineNumber](xs []T) T {
	var t T
	for _, x := range xs {
		t += x
	}
	return t
}

type IfaceHeadlineCloser interface {
	Close()
}

type IfaceHeadlineReadCloser interface {
	IfaceHeadlineCloser
}

var _ IfaceHeadlineShape = IfaceHeadlineSquare{}

type IfaceHeadlineSquare struct{}

func (s IfaceHeadlineSquare) Area() float64 { return 1 }

func IfaceHeadlineEmbeddedCall(e IfaceHeadlineEmbedder) float64 {
	return e.Area()
}

type IfaceHeadlineEmbedder struct {
	IfaceHeadlineShape
}
