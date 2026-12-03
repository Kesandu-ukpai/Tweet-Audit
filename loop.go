package main

import()

func audit(tweets []item, fbWords []string, jWords []string, APIKey string ) []item{
	kept := filter(tweets)
	//for each remaining tweet:
    // flagged(...)?  yes -> add to results, next tweet
    // askGemini(...) -> flag true? add to results
	for _, it := range kept{
		if flagged(it.Tweet.Text,fbWords){
	 		kept = append(kept, it)
	 	}
		flag, res, err := askGemini(kept, jWords, APIKey)
		if err != nil{
			return ""
		}
		kept = append(kept, res)
		return kept
	 }
}