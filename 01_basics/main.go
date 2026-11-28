package main

func main() {
	// fmt.Println(1 + 1)
	// //next line automatic
	// fmt.Println(3.5)
	// fmt.Println(true) //bool in Go

	// var a=5
	// var b=9
	// fmt.Println(a,b)

	// for i:=0;i<=5;i++{
	// 	if i==2 {           //curly brackets necessary
	// 		continue
	// 	}
	// 	fmt.Println(i)
	// }

	// for i:=range 10{     //0 to n-1 print direct
	// 	fmt.Println(i)
	// }

	// if age:=19; age>=18{            //variable declared inside if
	// 	fmt.Println("adult",age)
	// }

	//go does not have ternary, use normal if-else.

	//for switch refer to golang-playlist-main code.

	// switch day := "Sunday"; day {
	// case "Monday":
	// 	fmt.Println("Its Monday")
	// case "Tuesday":
	// 	fmt.Println("Its tuesday")
	// default:						//not case default.
	// 	fmt.Println("Holiday")
	// }

	// // multiple condition switch

	// // time= package of standard library.
	// switch time.Now().Weekday() { //not time.Now.Weekday
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("it's weekend")
	// default:
	// 	fmt.Println("it's workday")
	// }

	// type switch
	// whoAmI := func(i interface{}) { //func=a function, interface{}=any type value can be passed of i.
	// 	switch i.(type) {              //i.(type) returns data type of variable.
	// 	case int:
	// 		fmt.Println("its an integer")
	// 	case string:
	// 		fmt.Println("its a string")
	// 	case bool:
	// 		fmt.Println("its a boolean")
	// 	default:
	// 		fmt.Println("other")
	// 	}
	// }

	// whoAmI(55)
}
