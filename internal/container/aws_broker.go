package container

import (
	"context"
	"net/url"

	watersns "github.com/ThreeDotsLabs/watermill-aws/sns"
	watersqs "github.com/ThreeDotsLabs/watermill-aws/sqs"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	amazonsns "github.com/aws/aws-sdk-go-v2/service/sns"
	amazonsqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	transport "github.com/aws/smithy-go/endpoints"
	"github.com/samber/lo"
	"github.com/tupi-fintech/yby-go-pkg/broker"
	"github.com/tupi-fintech/yby-go-pkg/broker/sns"
	"github.com/tupi-fintech/yby-go-pkg/log"
	"github.com/tupi-fintech/yby-go-scaffold/internal/vault"
)

//nolint:unused // This function is kept for future use
func newSNSPublisher(ctx context.Context, brokerURL string) (broker.Publisher, error) {
	accountID := vault.Secrets.Broker.BrokerDestinyAWSAccountID
	region := vault.Secrets.Broker.AWSRegion

	snsOpts := []func(*amazonsns.Options){
		amazonsns.WithEndpointResolverV2(watersns.OverrideEndpointResolver{
			Endpoint: transport.Endpoint{
				URI: *lo.Must(url.Parse(brokerURL)),
			},
		}),
	}

	topicResolver, err := watersns.NewGenerateArnTopicResolver(accountID, region)
	if err != nil {
		log.With(ctx, log.Err(err)).Fatal("newSNSPublisher: failed to create topic resolver")
	}

	var awsConf aws.Config

	// Check if we're in local development mode
	isLocalDev := vault.Secrets.Environment == "local"

	if isLocalDev {
		awsConf = aws.Config{
			Credentials: aws.AnonymousCredentials{},
		}
	} else {
		awsConf, err = awsConfig.LoadDefaultConfig(ctx)
		if err != nil {
			return nil, err
		}
	}

	config := watersns.PublisherConfig{
		AWSConfig:     awsConf,
		OptFns:        snsOpts,
		TopicResolver: topicResolver,
	}

	brokerPublisher, err := sns.NewPublisher(config)
	if err != nil {
		return nil, err
	}

	return brokerPublisher, nil
}

//nolint:unused // This function is kept for future use
func newSubscriber(ctx context.Context, queueName broker.QueueName) (broker.Subscriber, error) {
	accountID := vault.Secrets.Broker.BrokerDestinyAWSAccountID
	region := vault.Secrets.Broker.AWSRegion
	brokerURLSNS := vault.Secrets.Broker.URLSNS
	brokerURLSQS := vault.Secrets.Broker.URLSQS

	snsOpts := []func(*amazonsns.Options){
		amazonsns.WithEndpointResolverV2(watersns.OverrideEndpointResolver{
			Endpoint: transport.Endpoint{
				URI: *lo.Must(url.Parse(brokerURLSNS)),
			},
		}),
	}

	sqsOpts := []func(*amazonsqs.Options){
		amazonsqs.WithEndpointResolverV2(watersqs.OverrideEndpointResolver{
			Endpoint: transport.Endpoint{
				URI: *lo.Must(url.Parse(brokerURLSQS)),
			},
		}),
	}

	topicResolver, err := watersns.NewGenerateArnTopicResolver(accountID, region)
	if err != nil {
		log.With(ctx, log.Err(err)).Fatal("failed to create topic resolver")
	}

	snsSubscriberConfig := watersns.SubscriberConfig{
		AWSConfig: aws.Config{
			Credentials: aws.AnonymousCredentials{},
		},
		OptFns:               snsOpts,
		TopicResolver:        topicResolver,
		GenerateSqsQueueName: sns.GenerateSQSQueueName(queueName),
	}

	sqsSubscriberConfig := watersqs.SubscriberConfig{
		AWSConfig: aws.Config{
			Region:      region,
			Credentials: aws.AnonymousCredentials{},
		},
		OptFns: sqsOpts,
	}

	brokerSubscriber, err := sns.NewSubscriber(snsSubscriberConfig, sqsSubscriberConfig)
	if err != nil {
		return nil, err
	}

	return brokerSubscriber, nil
}
