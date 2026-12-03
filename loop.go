package main

import(
	"fmt"
)

func audit(tweets []item, fbWords []string, jWords []string, APIKey string ) []item{
	kept := filter(tweets)
	//for each remaining tweet:
    // flagged(...)?  yes -> add to results, next tweet
    // askGemini(...) -> flag true? add to results
	var results []item
	for _, it := range kept{
		if flagged(it.Tweet.Text,fbWords){
	 		results = append(results, it)
			continue
	 	}
		flag, _, err := askGemini(it.Tweet.Text, jWords, APIKey)
		if err != nil{
			fmt.Println("tweet Id",  it.Tweet.Id, "error", err )
			continue
		}

		if flag == true{
			results = append(results, it)
		}
		
		
	 }
	 return results
}