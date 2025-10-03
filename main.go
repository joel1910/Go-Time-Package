package main

import (
	"fmt"
	"time"
)

func main() {

	str := "2025-09-30 14:45"

	// Parse using layout
	layout := "2006-01-02 15:04"

	t, err := time.Parse(layout, str)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("Parsed time:", t)

	currentTime := time.Now()
	fmt.Println(currentTime)

	fmt.Println(currentTime.Format("2006-01-02"))
	fmt.Println(currentTime.Format("02-Jan-2006 03:04 PM"))
	fmt.Println(currentTime.Format("Monday, 02 Jan 2006"))

	fmt.Println(currentTime.Date())
	fmt.Println(currentTime.Year())
	fmt.Println(currentTime.Month())
	fmt.Println(currentTime.Day())
	fmt.Println(currentTime.Date())
	fmt.Println(currentTime.Hour())
	fmt.Println(currentTime.Minute())
	fmt.Println(currentTime.Second())
	fmt.Println(currentTime.Nanosecond())
	fmt.Println(currentTime.Location())
	fmt.Println(currentTime.Weekday())

	myDate := time.Date(2001, 10, 19, 10, 20, 34, 456774, time.Local)
	fmt.Println(myDate)

	fmt.Println(myDate.Before(currentTime))
	fmt.Println(myDate.Equal(currentTime))
	fmt.Println(myDate.After(currentTime))

	difference := currentTime.Sub(myDate)

	fmt.Println(difference)

	fmt.Println(difference.Hours())
	fmt.Println(difference.Minutes())
	fmt.Println(difference.Seconds())
	fmt.Println(difference.Nanoseconds())

	fmt.Println(myDate.Add(difference))
	fmt.Println(myDate.Add(-difference))

	loc, _ := time.LoadLocation("Asia/Kolkata")
	now := time.Now().In(loc)
	fmt.Println("India time:", now)

	utc := time.Now().UTC()
	fmt.Println("UTC time:", utc)

}
