package main

import (
	"cettatools-telebot/internal/handlers"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"

	_ "cettatools-telebot/internal/apis"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
)

func toJSON(data map[string]interface{}) []byte {
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Fatal(err)
	}
	return jsonData
}

var bot *telego.Bot

func init() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	var err error
	bot, err = telego.NewBot(token, telego.WithDefaultDebugLogger())
	if err != nil {
		log.Fatalf("failed to create bot: %v", err)
	}
}

func handler(ctx context.Context, request events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	body := request.Body
	if len(body) == 0 {
		return events.LambdaFunctionURLResponse{
			Body:       "No body provided",
			StatusCode: 400,
		}, nil
	}

	var update telego.Update
	if err := json.Unmarshal([]byte(body), &update); err != nil {
		return events.LambdaFunctionURLResponse{
			Body:       fmt.Sprintf("Failed to parse update: %v", err),
			StatusCode: 400,
		}, nil
	}

	bh, _ := th.NewBotHandler(bot, nil)

	if update.Message != nil {
		var wg sync.WaitGroup
		wg.Go(func() {
			handlers.RouteMessage(bh)
		})
		wg.Wait()
	}
	// send update event
	if err := bh.BaseGroup().HandleUpdate(ctx, bot, update); err != nil {
		log.Printf("failed to handle update: %v", err)
	}

	return events.LambdaFunctionURLResponse{
		Body: string(toJSON(map[string]interface{}{
			"message": "OK!",
		})),
		StatusCode: 200,
	}, nil
}

func main() {
	lambda.Start(handler)
}
