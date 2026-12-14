package main

import (
	"LearnGO/company"
	"LearnGO/shapes"
	"bufio"
	"os"

	"LearnGO/library"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	library.RunMenu(scanner)
	shapes.RunShapes()
	company.RunMenu(scanner)
}

//func main() {
//	for _, arg := range os.Args[1:]{
//		days,err := strconv.Atoi(arg)
//
//		if err != nil{
//			fmt.Println("Uncorrect: ", arg)
//			continue
//
//
//		}
//		fmt.Println(days,loan.Fine(days))
//	}
//
//
//
//}
//
//
//
//
//
//
//
//

// // func main() {

// // 	var age int8
// // 	var name string
// // 	fmt.Print("Name: ")
// // 	fmt.Scan(&name)
// // 	fmt.Println("Hello "+ name)
// // 	fmt.Println("age: ")
// // 	fmt.Scan(&age)
// // 	fmt.Println("age: " +fmt.Sprint(age))
// // }
// func main(){
// // v, err := strconv.Atoi("abc")
// // fmt.Println(v, err)

// // ok := loan.ValidPeriod(14)
// // fmt.Println(ok)
// fmt.Println(7/2, 7.0/2, -7/2)
// }
