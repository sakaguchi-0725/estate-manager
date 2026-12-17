package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/config"
)

type SES struct {
	client *sesv2.Client
	from   string
}

func NewSES(ctx context.Context, region string, cfg config.SES) (*SES, error) {
	awsCfg, err := loadConfig(ctx, region)
	if err != nil {
		return nil, err
	}
	return &SES{client: sesv2.NewFromConfig(awsCfg), from: cfg.From}, nil
}

func (s *SES) SendMail(ctx context.Context, to, subject, body string) error {
	if _, err := s.client.SendEmail(ctx, &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(s.from),
		Destination:      &types.Destination{ToAddresses: []string{to}},
		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{Data: aws.String(subject), Charset: aws.String("UTF-8")},
				Body: &types.Body{
					Text: &types.Content{Data: aws.String(body), Charset: aws.String("UTF-8")},
				},
			},
		},
	}); err != nil {
		return fmt.Errorf("aws.SendMail: %w", err)
	}
	return nil
}
