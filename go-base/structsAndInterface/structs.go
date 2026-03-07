package structsandinterface

import "fmt"

type Point struct {
	X_ int
	Y_ int
}

type circle struct {
	r      int
	center Point
}

func Struct1() {
	var point1 Point
	point1.X_ = 0
	point1.Y_ = 1

	var point2 *Point
	point2 = new(Point)
	point2.X_ = 3
	point2.Y_ = 4

	point3 := new(Point)
	point3.X_ = 5
	point3.Y_ = 6

	point4 := Point{7, 8}
	point5 := &Point{7, 8}

	circle1 := &circle{12, (point4)}
	circle2 := &circle{12, (*point5)}

	fmt.Println(*circle1)
	fmt.Println(circle2)

}
