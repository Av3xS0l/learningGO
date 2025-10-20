// Patriks Gustavs Rinkevičs 241RDB044
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

type schedule struct {
	Start string
	Dest  string
	Day   string
	Time  string
	Price float32
}

func main() {
	db_file, err := os.Open("db.csv")
	if err != nil {
		return
	}
	timetable := []schedule{}
	var dienas = []string{"Pr", "Ot", "Tr", "Ce", "Pt", "St", "Sv"}
	defer db_file.Close()
	csv_reader := csv.NewReader(db_file)
	csv_reader.FieldsPerRecord = -1
	csv_reader.TrimLeadingSpace = true
	err_file, err := os.OpenFile("err.txt", os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0644)
	if err != nil {
		return
	}
	defer err_file.Close()

	for {
		rec, err := csv_reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			err_out(*err_file, rec)
			continue
		}
		if len(rec) != 5 {
			err_out(*err_file, rec)
			continue
		}

		// check if all fields are present and valid
		var record schedule

		// trim leading and trailing spaces
		for idx := range rec {
			rec[idx] = strings.TrimSpace(rec[idx])
		}

		// start
		record.Start = normalize(rec[0])

		// destination
		record.Dest = normalize(rec[1])

		// diena
		if slices.Contains(dienas, strings.TrimSpace(rec[2])) {
			record.Day = strings.TrimSpace(rec[2])
		} else {
			err_out(*err_file, rec)
			continue
		}

		// laiks
		if len(rec[3]) != 5 {
			err_out(*err_file, rec)
			continue
		}
		hrs, err := strconv.Atoi(rec[3][:2])
		if err != nil {
			err_out(*err_file, rec)
			continue
		}
		mins, err := strconv.Atoi(rec[3][3:])
		if err != nil {
			err_out(*err_file, rec)
			continue
		}
		if hrs > 23 || hrs < 0 || mins > 59 || mins < 0 {
			err_out(*err_file, rec)
			continue
		}
		record.Time = rec[3]

		// cena
		price, err := strconv.ParseFloat(rec[4], 32)
		if err != nil || price < 0 {
			err_out(*err_file, rec)
			continue
		}
		record.Price = float32(price)
		// all good - add to schedule
		timetable = append(timetable, record)
	}
	// ierakstīt json failā
	times_json, err := json.Marshal(timetable)
	if err != nil {
		return
	}
	jsonF, err := os.Create("bus.json")
	if err != nil {
		return
	}
	defer jsonF.Close()
	jsonF.Write(times_json)
	// Main programm loop
	var choice string
	for {
		fmt.Print(">")
		fmt.Scan(&choice)
		switch choice {
		case "print":
			print(timetable)
		case "json":
			toJson()
		case "find":
			find(timetable)
		case "error":
			f_error()
		case "exit":
			return
		default:
			fmt.Println("Invalid input")
		}
	}
}

func print(table []schedule) {
	var start, finish string
	fmt.Scan(&start)
	fmt.Scan(&finish)
	start, finish = normalize(start), normalize(finish)
	for _, item := range table {
		if item.Start == start && item.Dest == finish {
			fprint(item)
		}
	}
}

func find(table []schedule) {
	var day string
	fmt.Scan(&day)
	for _, item := range table {
		if item.Day == day {
			fprint(item)
		}
	}
}

func toJson() {
	raw_contents, err := os.ReadFile("bus.json")
	if err != nil {
		fmt.Println("Error reading bus.json:", err)
		return
	}
	var formated_json []byte
	formated_json, _ = json.MarshalIndent(json.RawMessage(raw_contents), "", "  ")
	fmt.Println(string(formated_json))
}

func f_error() {
	contents, _ := os.ReadFile("err.txt")
	fmt.Print(string(contents))
}

func err_out(err_file os.File, items []string) {
	for _, it := range items {
		_, err := err_file.WriteString(it + " ")
		if err != nil {
			return
		}
	}
	err_file.WriteString("\n")
}

func fprint(item schedule) {
	fmt.Printf("%v\t%v\t%v\t%v\t%v\n", item.Start, item.Dest, item.Day, item.Time, fmt.Sprintf("%.2f", item.Price))
}

func normalize(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)))
	result, _, _ := transform.String(t, s)
	return result
}
