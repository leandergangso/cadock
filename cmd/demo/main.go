package main

import "fmt"

func main() {
	d := &demo{}
	d.run()
}

type demo struct {
	val string
	ok  bool
}

func (d *demo) run() {
	d.one()
	fmt.Println(d)
}

func (d *demo) one() {
	d.val = "ok"
	d.ok = true
}
