# AWS EC2 Instance Manager

List your EC2 instances across regions and connect through SSM sessions.

## Features

- View all EC2 instances across multiple AWS regions
- Connect to instances via AWS Systems Manager (SSM) sessions
- **Configurable region selection** - choose regions via config, environment variables, or CLI

## Requirements

- AWS CLI installed and configured
- SSM sessions enabled in your AWS account

### Install AWS CLI

[Installation instructions](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html)

## Installation

```bash
go install github.com/glhou/aws-ec2/cmd/aws-ec2@latest
```

## Usage

### Basic Usage

```bash
aws-ec2
```

### Configure Regions

You can configure which AWS regions to query using multiple methods. **Priority order** (highest to lowest):

1. **Command-line flag** (`--regions`) - highest priority
2. **Environment variables** (`AWS_REGIONS`, `AWS_EC2_REGIONS`)
3. **Config file** (`~/.config/aws-ec2/config.yaml`) - lowest priority
4. **Default region** (`us-east-1`) - fallback

### Method 1: Command-Line Flag

```bash
aws-ec2 --regions us-east-1,ap-northeast-1,eu-west-1
```

### Method 2: Environment Variables

Set one of the following environment variables (comma-separated list):

```bash
# Standard format
export AWS_REGIONS="us-east-1,ap-northeast-1,eu-west-1"

# Project-specific format
export AWS_EC2_REGIONS="us-east-1,ap-northeast-1"
```

### Method 3: Config File (Recommended)

Create a configuration file at `~/.config/aws-ec2/config.yaml`:

```yaml
# AWS EC2 Configuration File
regions:
  - us-east-1      # US East (N. Virginia)
  - ap-northeast-1 # Asia Pacific (Tokyo)
  - eu-west-1      # Europe (Ireland)

# Or use comma-separated format:
# regions: us-east-1, ap-northeast-1, eu-west-1
```

### Method 4: Default Region

If no regions are configured, the tool defaults to `us-east-1`.

## Configuration Examples

### Query Multiple Regions via CLI

```bash
aws-ec2 --regions us-east-1,eu-central-1,ap-south-1
```

### Set Regions via Environment Variable (bash)

```bash
export AWS_REGIONS="us-east-1,ap-northeast-1,eu-west-1"
aws-ec2
```

### Set Regions via Environment Variable (zsh)

```bash
alias AWS_REGIONS="us-east-1,ap-northeast-1"
```

### Create Config File (bash)

```bash
mkdir -p ~/.config/aws-ec2
cat > ~/.config/aws-ec2/config.yaml <<EOF
regions:
  - us-east-1
  - ap-northeast-1
EOF
aws-ec2
```

## AWS Region IDs

Common AWS region IDs:

| Region | ID |
|--------|-----|
| US East (N. Virginia) | us-east-1 |
| US West (Oregon) | us-west-2 |
| Europe (Ireland) | eu-west-1 |
| Asia Pacific (Tokyo) | ap-northeast-1 |
| Asia Pacific (Singapore) | ap-southeast-1 |
| Asia Pacific (Mumbai) | ap-south-1 |
| Europe (Frankfurt) | eu-central-1 |

[Full list of AWS regions](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/region-name.html)

## How It Works

1. The tool queries the AWS CLI to list EC2 instances in each configured region
2. Instances are displayed in a TUI (Text User Interface)
3. Select an instance to connect via SSM session

## License

MIT License
