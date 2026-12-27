package main

import (
	"context"
	"errors"
	"flag"
	"os"
	"time"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/chateval"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/dto"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/service"
)

// evalChatbot asks Gemini every test question and prints the score.
// It uses real quota: one index run plus two calls per question.
func evalChatbot(ctx context.Context, ai service.AIService, args []string) error {
	flags := flag.NewFlagSet("eval-chatbot", flag.ExitOnError)
	delay := flags.Duration("delay", 4*time.Second, "jeda antarpertanyaan, supaya tidak melewati batas kuota per menit")
	flags.Parse(args)

	if os.Getenv("GEMINI_API_KEY") == "" {
		return errors.New("GEMINI_API_KEY belum diisi")
	}
	if err := errors.Join(ai.IndexBusinessContext(ctx), ai.IndexFAQ(ctx), ai.IndexProperties(ctx)); err != nil {
		return err
	}
	questions, err := chateval.Questions()
	if err != nil {
		return err
	}
	return chateval.Run(ctx, os.Stdout, questions, *delay, func(ctx context.Context, q string) (string, []string, error) {
		res, err := ai.Chat(ctx, dto.ChatRequest{Message: q})
		if err != nil {
			return "", nil, err
		}
		return res.Answer, res.Sources, nil
	})
}
