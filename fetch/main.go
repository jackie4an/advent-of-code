package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"aoc"
)

const urlFormat = "https://adventofcode.com/2026/day/%d/input"

var day = flag.Int("day", 0, "day of aoc's problem")

func main() {
	flag.Parse()
	if *day < 1 || *day > 31 {
		log.Fatal("invalid day: must be between 1 and 31")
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
	url := fmt.Sprintf(urlFormat, *day)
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
	dir := aoc.InputDir(*day)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("make dir: %w", err)
	}

	path := aoc.InputPath(*day)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open file to write: %w", err)
	}

	if n, err := io.Copy(f, input); err != nil {
		return fmt.Errorf("written %d bytes: %w", n, err)
	}
	f.Close()

	log.Printf("INFO: body saved to %s\n", path)

	return nil
}
