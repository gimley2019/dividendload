package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"mylib2"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type DividenderRec struct {
	Symbol string
}

func main() {
	var err error
	var stocks []string
	var startDate time.Time
	var startDateStr string
	fmt.Printf("Welcome to Dividend Load")
	envFlag := flag.String("env", "DEV", "Environment: dev or prod")
	symbolFlag := flag.String("symbol", "0", "specific symbol. if none given will run all symbols")
	modeFlag := flag.String("mode", "NEW", "means get upcoming dividends only for all symbols. HISTORY would be to run the full load")
	startDateFlag := flag.String("start", "TODAY", "Provide a date in YYYY-MM-DD format or default will be todays date")

	flag.Parse()
	mylib2.InitDB(*envFlag)

	if *symbolFlag == "0" {
		stocks = GetAllStocks()
	} else {
		if *symbolFlag == "DIVIDENDERS" {
			var insertArray []interface{}
			stocks, err = ReadSymbols("dividenders.csv")
			if err != nil {
				fmt.Printf("Error reading dividenders file\n")
				return
			}
			for i, s := range stocks {
				var divRec DividenderRec
				if i == 0 {
					continue
				}
				divRec.Symbol = s
				insertArray = append(insertArray, divRec)
			}
			mylib2.DeleteAllGeneric("dividenders")
			mylib2.InsertManyGeneric(insertArray, "dividenders")
		} else {
			stocks = append(stocks, strings.Split(*symbolFlag, ",")...)
		}

	}
	if *startDateFlag != "TODAY" {
		startDate, err = time.Parse("2006-01-02", *startDateFlag)
		if err != nil {
			fmt.Printf("Invalid start date. Exiting.%v\n", *startDateFlag)
			return
		}
		startDateStr = *startDateFlag
	} else {
		startDate = time.Now()
		startDateStr = startDate.Format("2006-01-02")
	}
	if *modeFlag == "HISTORY" {
		for _, symbol := range stocks {
			fmt.Printf("loading %v\n", symbol)
			var insertArray []interface{}
			divhist := mylib2.GetDividendHistory(symbol)
			for _, div := range divhist {
				div.DateDt, err = time.Parse("2006-01-02", div.Date)
				if err != nil {
					div.DateDt, _ = time.Parse("2006-01-02", "0001-01-01")
				}
				div.DeclarationDateDt, err = time.Parse("2006-01-02", div.DeclarationDate)
				if err != nil {
					div.DeclarationDateDt, _ = time.Parse("2006-01-02", "0001-01-01")
				}
				div.PaymentDateDt, err = time.Parse("2006-01-02", div.PaymentDate)
				if err != nil {
					div.PaymentDateDt, _ = time.Parse("2006-01-02", "0001-01-01")
				}
				div.RecordDateDt, err = time.Parse("2006-01-02", div.RecordDate)
				if err != nil {
					div.RecordDateDt, _ = time.Parse("2006-01-02", "0001-01-01")
				}
				filter := bson.D{{Key: "datedt", Value: div.DateDt}, {Key: "symbol", Value: symbol}}
				if !mylib2.IsThereGeneric(filter, "dividendhistory") {
					insertArray = append(insertArray, div)
				}
			}
			mylib2.InsertManyGeneric(insertArray, "dividendhistory")
			fmt.Printf("Inserted %v records for %v\n", len(insertArray), symbol)
		}
	}
	if *modeFlag == "NEW" {

		upcomingDivs := mylib2.GetUpcomingDividends(startDateStr, "2027-01-01")
		for _, div := range upcomingDivs {
			div.RecordDateDt, err = time.Parse("2006-01-02", div.RecordDate)
			if err != nil {
				div.DateDt, _ = time.Parse("2006-01-02", "0001-01-01")
			}
			if div.RecordDateDt.After(startDate) {
				div.DeclarationDateDt, err = time.Parse("2006-01-02", div.DeclarationDate)
				if err != nil {
					div.DeclarationDateDt, _ = time.Parse("2006-01-02", "0001-01-01")
				}
				div.PaymentDateDt, err = time.Parse("2006-01-02", div.PaymentDate)
				if err != nil {
					div.PaymentDateDt, _ = time.Parse("2006-01-02", "0001-01-01")
				}
				fmt.Printf("%v\n", div)
			}
		}
	}
}

func ReadSymbols(f string) ([]string, error) {
	var list []string

	fullName := f
	file, err := os.Open(fullName)

	// Checks for the error
	if err != nil {
		fmt.Printf("File I/O error: cannot read file %v\n", err)
		return list, err
	}

	// Closes the file
	defer file.Close()
	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Error reading records")
		return list, err
	}
	for _, rec := range records {
		list = append(list, rec[0])
	}
	return list, err
}
func GetAllStocks() []string {
	dataDt, err := mylib2.FindMaxDateOptions()
	if err != nil {
		panic("can't get max date from options collection")
	}
	filter := bson.D{{Key: "datadate", Value: dataDt}}
	ok, symbols := mylib2.GetDistinctStrings2(filter, "underlyingsymbol", "options")
	if !ok {
		log.Fatal("Can't get symbol list from options")
	}
	return symbols
}
