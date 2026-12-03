package main

import  (
	"os"
	"encoding/csv"
	"fmt"
)

func writeCSV(tweets []item, username string, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)

	if err := writer.Write([]string{"tweet_url", "deleted"}); err != nil {
		return err
	}

	for _, it := range tweets {
		url := fmt.Sprintf("https://x.com/%s/status/%s", username, it.Tweet.Id)
		if err := writer.Write([]string{url, "false"}); err != nil {
			return err
		}
	}

	writer.Flush()
	return writer.Error()
}