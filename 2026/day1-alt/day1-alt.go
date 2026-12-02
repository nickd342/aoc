package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

func main() {
	// read the file to be processed
	file, ferr := os.ReadFile("day1-input.txt")
	if ferr != nil {
		log.Fatal(ferr)
	}
	// fmt.Println(string(file))

	// break the file into a slice of stings
	packagenums := strings.Fields(string(file))
	// fmt.Println(packagenum)

	db, err := sql.Open("sqlite", "day1-alt.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
			DROP TABLE IF EXISTS boxvalues
	`)
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`
			CREATE TABLE IF NOT EXISTS boxvalues (
			id 		INTEGER PRIMARY KEY AUTOINCREMENT,
			value 	INTEGER NOT NULL)
	`)
	if err != nil {
		log.Fatal(err)
	}

	for i := 0; i < len(packagenums); i++ {
		_, err = db.Exec(`
		INSERT INTO boxvalues (value) VALUES (?)`, packagenums[i])
		if err != nil {
			log.Fatal(err)
		}
	}

	rows, err := db.Query(`SELECT id, value FROM boxvalues`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, value int
		if err := rows.Scan(&id, &value); err != nil {
			log.Fatal(err)
		}
		//fmt.Println(id, value)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	countsd, err := db.Query(`
		SELECT value, COUNT(*) AS times
		FROM boxvalues
		GROUP BY value
		ORDER BY times DESC
		LIMIT 3`)
	if err != nil {
		log.Fatal(err)
	}
	defer countsd.Close()

	productd := 1
	fmt.Println("The three most common values are:")
	for countsd.Next() {
		var value, times int
		if err := countsd.Scan(&value, &times); err != nil {
			log.Fatal(err)
		}
		fmt.Println(value)
		productd *= value
	}
	if err := countsd.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Print("The answer to day 1 part 1 is: ")
	fmt.Println(productd)

	for rows.Next() {
		var id, value int
		if err := rows.Scan(&id, &value); err != nil {
			log.Fatal(err)
		}
		//fmt.Println(id, value)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	countsa, err := db.Query(`
		SELECT value, COUNT(*) AS times
		FROM boxvalues
		GROUP BY value
		ORDER BY times ASC
		LIMIT 3`)
	if err != nil {
		log.Fatal(err)
	}
	defer countsa.Close()

	producta := 1
	fmt.Println("The three least common values are:")
	for countsa.Next() {
		var value, times int
		if err := countsa.Scan(&value, &times); err != nil {
			log.Fatal(err)
		}
		fmt.Println(value)
		producta *= value
	}
	if err := countsa.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Print("The answer to day 1 part 2 is: ")
	fmt.Println(producta)

}
