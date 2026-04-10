# CettaTools Telebot: Your Free Forever Telegram Bot Solution

Unlock the power of a fully functional Telegram bot at **no cost—forever**! This innovative Go-based bot leverages AWS Lambda's generous free tier to deliver essential utilities without ever charging your wallet. Experience the thrill of serverless deployment, where scaling and maintenance are handled seamlessly, allowing you to focus on what matters most.

## Features

- **WHOIS Lookup**: Instantly query domain information with lightning-fast responses using the [Whois API](https://rapidapi.com/cettalabs-technologies-cettalabs-technologies-default/api/whois-api-domain-whois-checker1).
- **Fun Facts Generator**: Delight users with random, entertaining facts powered by the [KnowLedger API](https://rapidapi.com/cettalabs-technologies-cettalabs-technologies-default/api/knowledger-daily-unique-fun-facts).
- **Smart Message Routing**: Efficiently handle Telegram updates for a smooth user experience.

These features leverage APIs from CettaLabs Technologies' SaaS offerings, providing reliable and up-to-date data.

## Prerequisites

- Go 1.19+
- AWS CLI configured
- Terraform >= 1.0
- Telegram bot token from @BotFather

## Deployment

1. Clone the repository.
2. Set your Telegram bot token in `terraform/terraform.tfvars`.
3. Run `make deploy` to build and deploy to AWS Lambda.

For detailed deployment steps, see [terraform/README.md](./terraform/README.md).

## Usage

Once deployed, configure your Telegram bot's webhook to point to the Lambda Function URL provided by Terraform.