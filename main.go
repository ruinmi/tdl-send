package main

import (
	"context"
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/go-faster/errors"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/message"
	"github.com/iyear/tdl/extension"
	"github.com/mattn/go-colorable"
	"github.com/spf13/pflag"
)

type Message struct {
	To      *string
	Message *string
}

func (u Message) Empty() bool {
	return u.To == nil && u.Message == nil
}

func main() {
	message, showHelp, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if showHelp {
		return
	}

	extension.New(extension.Options{
		UpdateHandler: nil,
		Middlewares:   nil,
		Logger:        nil,
	})(func(ctx context.Context, e *extension.Extension) error {
		err = sendText(e.Client(), ctx, message)
		if err != nil {
			return errors.Wrap(err, "send message")
		}
		color.Green("发送成功！")
		return nil
	})
}

func sendText(client *telegram.Client, ctx context.Context, msg Message) error {

	return client.Run(ctx, func(ctx context.Context) error {
		s := message.NewSender(client.API())

		// Resolves @my_channel and gets tg.InputPeerClass.
		_, err := s.Resolve(*msg.To).Text(ctx, *msg.Message)
		if err != nil {
			return err
		}

		// Sends message to channel
		return err
	})
}

func parseFlags(args []string) (Message, bool, error) {
	var messageGet Message

	var (
		to  string
		msg string
	)

	flagSet := pflag.NewFlagSet("tdl-send", pflag.ContinueOnError)
	writer := colorable.NewColorable(os.Stdout)
	flagSet.SetOutput(writer)
	flagSet.StringVarP(&to, "to", "t", "", "发送给")
	flagSet.StringVarP(&msg, "message", "m", "", "消息内容")
	flagSet.Usage = func() {
		fmt.Fprintln(writer, "Usage of tdl-send:")
		flagSet.PrintDefaults()
	}

	if err := flagSet.Parse(args); err != nil {
		if err == pflag.ErrHelp {
			return messageGet, true, nil
		}
		return messageGet, false, err
	}

	messageGet.To = &to
	messageGet.Message = &msg

	if to == "" || msg == "" {
		flagSet.Usage()
		return messageGet, false, errors.New("missing required flags: --to and --message")
	}

	return messageGet, false, nil
}
