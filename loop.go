package main

import(
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

const maxAttempts = 3 // 1 try + 2 retries

// true only for errors that might fix themselves if we wait
func isTransient(err error) bool{
	// our 30 second timeout ran out
	if errors.Is(err, context.DeadlineExceeded){
		return true
	}

	msg := strings.ToLower(err.Error())
	signs := []string{
		"service_unavailable",
		"high demand",
		"too_many_requests",
		"rate_limit",
		"resource_exhausted",
		"internal_error",
	}
	for _, sign := range signs{
		if strings.Contains(msg, sign){
			return true
		}
	}
	return false
}

func askWithRetry(text string, rules []string, g generator) (bool, string, error){
	var flag bool
	var reason string
	var err error

	for attempt := 1; attempt <= maxAttempts; attempt++{
		flag, reason, err = askGemini(text, rules, g)

		// success, or an error that retrying won't fix
		if err == nil || !isTransient(err){
			return flag, reason, err
		}

		if attempt < maxAttempts{
			wait := time.Duration(attempt) * 2 * time.Second // 2s, then 4s
			fmt.Println("temporary error, retrying in", wait)
			time.Sleep(wait)
		}
	}
	return false, "", err // gave up
}

func audit(tweets []item, fbWords []string, jWords []string, g generator ) ([]item, int){
	kept := filter(tweets)
	//for each remaining tweet:
    // flagged(...)?  yes -> add to results, next tweet
    // askGemini(...) -> flag true? add to results
	var results []item
	calls := 0
	failed := 0
	for _, it := range kept{

		if isLinkOnly(it.Tweet.Text){
			continue
		}
		if flagged(it.Tweet.Text,fbWords){
			results = append(results, it)
			continue
		}
		calls++
		flag, reason, err := askWithRetry(it.Tweet.Text, jWords, g)
		if err != nil{
			fmt.Println("tweet Id",  it.Tweet.Id, "error", err )
			failed++
			continue
		}
		fmt.Println("reason", reason)

		if flag{
			results = append(results, it)
		}
	}
	fmt.Println("failed calls:", failed)
	return results, calls
}