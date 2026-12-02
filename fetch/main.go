package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"aoc"
)

const urlFormat = "https://adventofcode.com/%d/day/%d/input"

var (
	currentYear = time.Now().Year()
	currentDay  = time.Now().Day()
)

var (
	yearHelpMsg = fmt.Sprintf("aoc year: between 2015 and %d", currentYear)
	year        = flag.Int("year", currentYear, yearHelpMsg)
	day         = flag.Int("day", currentDay, "day of puzzle: between 1 and 31")
)

func main() {
	flag.Parse()
	if errors := validate(); len(errors) != 0 {
		log.Printf("errors: %s", strings.Join(errors, ", "))
		flag.Usage()
		os.Exit(1)
	}

	if err := setEnv(); err != nil {
		log.Fatal(err)
	}

	body := aoc.Must(fetch())
	defer body.Close()
	if err := save(body); err != nil {
		log.Fatal(err)
	}
}

func validate() []string {
	errors := []string{}
	if *year < 2015 || *year > currentYear {
		errors = append(errors, fmt.Sprintf("invalid year: %d", *year))
	}
	if *day < 1 || *day > 31 {
		errors = append(errors, fmt.Sprintf("invalid day: %d", *day))
	}
	return errors
}

func setEnv() error {
	env := aoc.Must(os.Open("secrets/.env"))
	defer env.Close()
	buf := bufio.NewScanner(env)
	for buf.Scan() {
		line := strings.Split(buf.Text(), "=")
		if len(line) < 2 {
			log.Printf("invalid line: %s", line)
			continue
		}
		if err := os.Setenv(line[0], line[1]); err != nil {
			return fmt.Errorf("set env %s: %w", line, err)
		}
	}
	if err := buf.Err(); err != nil {
		return fmt.Errorf("buf: %w", err)
	}
	return nil
}

func fetch() (io.ReadCloser, error) {
	url := fmt.Sprintf(urlFormat, *year, *day)
	c := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Add("Cookie", "session="+os.Getenv("SESSION"))

	log.Println("INFO: making request...")

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Print(err)
		}
		resp.Body.Close()
		return nil, fmt.Errorf("unexpected status: %s: %s", resp.Status, b)
	}

	log.Printf("INFO: status: %s\n", resp.Status)

	return resp.Body, nil
}

func save(input io.Reader) error {
	inputPath := aoc.InputPath(*year, *day)
	dir := path.Dir(inputPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("make dir: %w", err)
	}

	f, err := os.OpenFile(inputPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open file to write: %w", err)
	}

	if n, err := io.Copy(f, input); err != nil {
		return fmt.Errorf("written %d bytes: %w", n, err)
	}
	f.Close()

	log.Printf("INFO: body saved to %s\n", inputPath)

	return nil
}
