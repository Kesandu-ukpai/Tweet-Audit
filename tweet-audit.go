package main

import(

	"context"
	"os"
	"fmt"
	"bytes"
	"encoding/json"
	"strings"
	"time"
	"errors"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
	
	
)

/**
create a struct for the things to return
read the file in memory
theres nothing about returning struct just bytes
wth do i do with the bytes

*/

type tweet struct{

	Id  string `json:"id_str"`
	Text string `json:"full_text"`
	Date string `json:"created_at"`
}

type item struct{
	//the last tweet in json is refencing the one in the archive tweet.js file
	Tweet tweet `json:"tweet"`
}

type criteria struct{
	Words []string `json:"forbidden_words"`
	Rule []string `json:"judgment_rules"`
}

type config struct{
	Criteria criteria `json:"criteria"`
	APIKey string `json:"api_key"`
	Username string`json:"username"`
}

//new struct to hold the gemini response
type response struct{
	Flag bool`json:"flag"`
	Reason string`json:"reason"`
}

// anything that can take a prompt and give back text
type generator interface{
	Generate(prompt string) (string, error)
}

// the real one, holds the client so we build it once
type geminiClient struct{
	client *genai.Client
}

//to catch retweets
func isRetweeted(text string) bool{
	return strings.HasPrefix(text, "RT @")
}

func isLinkOnly(text string) bool {
	words := strings.Fields(text)

	if len(words) == 0 {
		return true
	}

	for _, word := range words {
		if !strings.HasPrefix(word, "https://t.co/") {
			return false
		}
	}

	return true
}


//this is a filter for the good ones
func filter(allTweets []item) []item {
	var kept []item
	for _, it := range allTweets{
		if !isRetweeted(it.Tweet.Text){
		kept = append(kept, it)
		}
	}
	return kept  
}

//read config file from config.json
func loadConfig() (config, error){
	file, err := os.ReadFile("config.json")
	if err != nil{
		fmt.Println(err)
		return config{}, err
	}

	var rules config

	err = json.Unmarshal(file, &rules)
	if err != nil {
		fmt.Println(err)
		return config{},err
	}
	return rules, nil
}

//function that return true or false based on sensitive words, just one tweet
func flagged(text string, words []string) bool{
	//takes the the tweet values turn them to lowercase
	lowerText:= strings.ToLower(text)
	//check for the flagged words

	for _, value := range words{
		if strings.Contains(lowerText, strings.ToLower(value)){
			return true
		}
		
	}

	return false

	
}

// builds the client, runs once
func newGeminiClient(APIKey string) (geminiClient, error){
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{APIKey: APIKey})
	if err != nil {
		return geminiClient{}, err
	}
	return geminiClient{client: client}, nil
}

//using gemini 3.5 flash model
func (g geminiClient) Generate(text string) (string, error){
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	input := interactions.NewInteractionsInput(text)

	res, err := g.client.Interactions.Create(ctx, operations.CreateInteractionRequest{
		Body: operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
			Model: interactions.Model("gemini-3.5-flash-lite"),
			Input: &input,
		}),
	})
	if err != nil {
		return "", err
	}

	if res.Interaction.OutputText == nil{
		return "", errors.New("no output text returned")
	} 
	return  *res.Interaction.OutputText,  nil
}


func askGemini(text string, rules []string, g generator ) (bool, string, error){

	rule := strings.Join(rules, "\n")

	prompt := fmt.Sprintf(`
		you are a tweet evaluation assistant.

		evaluate the following against this rules.

		Rules: %s
		Tweet: %s

		Reply with ONLY this JSON, nothing else, no markdown.
		set flag to true if the tweet breaks ANY of the rules, 
		otherwise false
		{"flag": true, "reason": "one short sentence"}
	`, rule, text)

	//pass prompt
	reply, err := g.Generate(prompt)
	if err != nil {
		return false, "", err
	}
	// fmt.Printf("C: reply = [%s]\n", reply)
	// fmt.Println(reply)

	var res response

	err = json.Unmarshal([]byte(reply), &res)
	if err != nil{
		return false, "", err
	}
	
	return res.Flag, res.Reason, err
} 

func main(){
	// fmt.Println("start main top")
//read file inn memory
	data, err := os.ReadFile("archive/tweets.js")
	if err != nil {
		fmt.Println(err)
			return
	}

//cut of the unecessary part that is causing problem
	line := bytes.IndexByte(data, '[')
	if line < 0 {
		fmt.Println("lower than 0")
		return
	}
	
	data = data[line:]

	var items []item

	err = json.Unmarshal(data, &items)
	if err != nil{
		fmt.Println(err)
		return
	}
	
	cfg, err := loadConfig()
	if err != nil {
		fmt.Println(err)
		return
	}

	// build the client once
	g, err := newGeminiClient(cfg.APIKey)
	if err != nil {
		fmt.Println(err)
		return
	}

	//loop the whole tweet and  pass it to flagged one at a time
	// count := 0
	// for index, it := range items{
	// 	if flagged(it.Tweet.Text, cfg.Criteria.Words){
	// 		count++
	// 		fmt.Println("ID of tweet:",  index, "Tweet:" ,it.Tweet.Text)
	// 	}
	// }
	

	//catch retweet
	// counts := 0
	// for _, it := range items {
	// 	if isRetweeted(it.Tweet.Text){
	// 		counts++
	// 		fmt.Println(it.Tweet.Text)
	// 	}
	// }

	// res, err := gemini("say Hi", cfg.APIKey)
	// if err != nil{
	// 	fmt.Println(err)
	// }

	// fmt.Println(res)


	//testing gemini brev!!
	// fmt.Println("start calling askGemini")
	// flag, answer, err := askGemini(" When I'm having a shitty day, Twitter always cracks me up, man. What is this?", cfg.Criteria.Rule, cfg.APIKey)
	// fmt.Println(flag, answer)


	start := time.Now() 
	audited, calls := audit(items[:50], cfg.Criteria.Words, cfg.Criteria.Rule, g) // CHANGED
	elapsed := time.Since(start) 

	
	fmt.Println("total time:", elapsed)
	fmt.Println("gemini calls:", calls)
	if calls > 0 {
		fmt.Println("seconds per call:", elapsed.Seconds()/float64(calls))
	}

	for _, it := range audited{
		fmt.Println(it.Tweet.Text)
	}
	if err := writeCSV(audited, cfg.Username, "flagged_tweets.csv"); err != nil {
	fmt.Println(err)
	return
}
	
	


	// without_RT := filter(items)

	// fmt.Println("filtered", without_RT)
	// fmt.Println("flagged:", count )
	// fmt.Println(len(items), items[0].Tweet.Id, items[0].Tweet.Text, items[0].Tweet.Date)
}