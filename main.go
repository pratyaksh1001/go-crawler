package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	arguments := os.Args[1:]
	if len(arguments) == 0 {
		fmt.Println("no website provided")
		os.Exit(1)
	} else if len(arguments) > 3 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	} else {
		fmt.Println("starting crawl of:" + arguments[0])
	}
	workers, _ := strconv.Atoi(arguments[1])
	maxPages, _ := strconv.Atoi(arguments[2])
	res := crawlStarter(arguments[0], workers, maxPages)
	writeJSONReport(res, "report.json")
	// if err != nil {
	// 	fmt.Println(err.Error())
	// } else {
	// 	fmt.Println(res)
	// }
}
