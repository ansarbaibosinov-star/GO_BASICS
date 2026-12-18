package main

import (
	"LearnGO/bank"
	"LearnGO/company"
	"LearnGO/library"
	"LearnGO/shapes"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	menu := []string{"1.Library", "2.Shapes", "3.Company", "4.Bank", "0.Exit"}
	for {
		for i := 0; i < len(menu); i++ {
			fmt.Println(menu[i])
		}
		fmt.Print("Choice: ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			library.RunMenu(scanner)
		case "2":
			shapes.RunShapes()
		case "3":
			company.RunMenu(scanner)

		case "4":
			bank.RunMenu(scanner)

		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Try again.")

		}

	}

	//library.RunMenu(scanner)
	//shapes.RunShapes()
	//company.RunMenu(scanner)
	//bank.RunMenu(scanner)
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
