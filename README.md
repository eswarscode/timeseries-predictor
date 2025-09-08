# Go Time Series Predictor with LangChain

A Go program that uses the LangChain framework to predict time series data using OpenAI's GPT models.

## Features

- Time series data structures and management
- LangChain Go integration with OpenAI (`github.com/tmc/langchaingo v0.1.12`)
- OpenAI GPT-4 model integration for predictions
- Synthetic data generation for demonstration
- LLM-based trend analysis using natural language processing
- Multi-step ahead predictions with pattern recognition
- Configurable lookback window (14-day default)
- Robust response parsing from LLM predictions
- Context-aware data formatting for optimal LLM input

## Prerequisites

- Go 1.21 or higher
- OpenAI API key

## Setup

1. Install dependencies:
```bash
go mod tidy
```

2. Set your OpenAI API key:
```bash
export OPENAI_API_KEY="your-openai-api-key-here"
```

## Usage

Run the program:
```bash
go run main.go
```

Or build and run:
```bash
go build -o timeseries-predictor .
./timeseries-predictor
```

## Program Structure

### Core Components

- **`TimeSeriesData`**: Represents individual data points with timestamp and value
- **`TimeSeriesPredictor`**: Main class handling LLM integration and predictions
  - Contains LangChain LLM client
  - Manages time series data collection
  - Handles configurable lookback window

### Key Methods

- **`NewTimeSeriesPredictor(apiKey, window)`**: Creates predictor with OpenAI client
- **`GenerateSampleData(days)`**: Creates synthetic time series data with trend, seasonality, and noise
- **`PredictNext(ctx, steps)`**: Uses GPT-4 to predict future values via LangChain
- **`AnalyzeTrends(ctx)`**: Provides natural language trend analysis using LLM
- **`formatDataForPrompt()`**: Formats time series data for optimal LLM context
- **`parsePredictions(response)`**: Extracts numerical predictions from LLM responses

### LangChain Integration Details

- **LLM Model**: OpenAI GPT-4
- **Framework**: `github.com/tmc/langchaingo`
- **Context Management**: Uses Go context for request handling
- **Prompt Engineering**: Structured prompts for time series analysis
- **Response Processing**: Robust parsing of comma-separated predictions

## Dependencies

```go
require (
    github.com/tmc/langchaingo v0.1.12
)

// Indirect dependencies
require (
    github.com/dlclark/regexp2 v1.10.0 // indirect
    github.com/google/uuid v1.6.0 // indirect  
    github.com/pkoukk/tiktoken-go v0.1.6 // indirect
)
```

## Example Output

```
Generating sample time series data...

Recent Time Series Data:
Date: 2025-08-31, Value: 102.34
Date: 2025-09-01, Value: 105.67
Date: 2025-09-02, Value: 99.23
Date: 2025-09-03, Value: 101.45
Date: 2025-09-04, Value: 104.12
Date: 2025-09-05, Value: 106.78
Date: 2025-09-06, Value: 103.56

=== Trend Analysis ===
The time series shows an upward trend with weekly seasonality patterns. 
The data exhibits moderate volatility with cyclical behavior typical of 
weekly business cycles. Recent values indicate continuing growth momentum 
with some natural fluctuation around the trend line.

=== Predictions ===
Predicted next 3 values:
Date: 2025-09-07, Predicted Value: 108.45
Date: 2025-09-08, Predicted Value: 106.23
Date: 2025-09-09, Predicted Value: 109.78

=== Validation ===
Note: This is a demonstration. For real validation, you would:
1. Split data into train/test sets
2. Compare predictions against actual values
3. Calculate metrics like RMSE, MAE, MAPE
```

## Technical Implementation

### LLM Prompt Structure
The program uses carefully crafted prompts that include:
- Clear role definition ("time series prediction expert")
- Historical data context (last 14 data points)
- Specific output format requirements
- Pattern analysis instructions

### Data Processing
- **Synthetic Data Generation**: Creates realistic patterns with:
  - Linear trend component
  - Weekly seasonality (sine wave)
  - Pseudo-random noise
- **Context Window**: Uses configurable lookback period for LLM context
- **Response Parsing**: Robust extraction of numerical values from text responses

### Error Handling
- API key validation
- LLM response parsing with fallback
- Context timeout management
- Graceful degradation for invalid predictions

## Advantages of LLM-Based Approach

1. **Pattern Recognition**: GPT-4's ability to recognize complex patterns in data
2. **Natural Language Analysis**: Human-readable trend explanations
3. **Flexibility**: No need to pre-define mathematical models
4. **Contextual Understanding**: Can incorporate external knowledge
5. **Multi-step Predictions**: Handles sequence forecasting naturally

## Limitations and Considerations

1. **API Dependency**: Requires internet connection and OpenAI API access
2. **Cost**: API calls incur usage costs
3. **Latency**: Network requests add prediction time
4. **Consistency**: LLM outputs may vary between runs
5. **Validation**: Requires careful evaluation against traditional methods

## Production Considerations

- **Hybrid Approach**: Consider combining with traditional forecasting methods
- **Error Handling**: Implement comprehensive error recovery
- **Rate Limiting**: Manage API call frequency
- **Caching**: Cache recent predictions to reduce API calls
- **Validation**: Cross-validate against historical data
- **Monitoring**: Track prediction accuracy over time

## Extensions and Improvements

- Add support for different LLM providers
- Implement ensemble methods combining LLM and traditional approaches
- Add data preprocessing and cleaning capabilities
- Include confidence intervals in predictions
- Support for multivariate time series
- Real-time streaming predictions
- Custom seasonality period detection

## Docker Deployment

### Building the Docker Image

```bash
# Build the Docker image
docker build -t timeseries-predictor:latest .

# Run the container
docker run -e OPENAI_API_KEY="your-api-key-here" timeseries-predictor:latest
```

### Docker Compose (Optional)

Create a `docker-compose.yml` file:

```yaml
version: '3.8'
services:
  timeseries-predictor:
    build: .
    environment:
      - OPENAI_API_KEY=${OPENAI_API_KEY}
    restart: unless-stopped
```

Run with:
```bash
export OPENAI_API_KEY="your-api-key-here"
docker-compose up -d
```

## Kubernetes Deployment

### Quick Deployment with Kubectl

1. **Create the namespace and secret:**
```bash
# Apply Kubernetes manifests
kubectl apply -f k8s/namespace.yaml

# Create the OpenAI API key secret
kubectl create secret generic openai-secret \
  --from-literal=openai-api-key=your-api-key-here \
  --namespace timeseries-predictor
```

2. **Deploy the application:**
```bash
# Deploy all components
kubectl apply -f k8s/
```

3. **Check deployment status:**
```bash
kubectl get pods -n timeseries-predictor
kubectl logs -n timeseries-predictor -l app=timeseries-predictor
```

### Available Kubernetes Resources

- **`k8s/namespace.yaml`** - Creates dedicated namespace
- **`k8s/secret.yaml`** - Template for OpenAI API key secret
- **`k8s/deployment.yaml`** - Main application deployment
- **`k8s/service.yaml`** - Service for internal communication
- **`k8s/cronjob.yaml`** - Scheduled predictions every 6 hours

## Helm Chart Deployment

### Installing with Helm

1. **Add your API key to values:**
```bash
# Option 1: Set API key in values.yaml
helm install timeseries-predictor ./helm/timeseries-predictor \
  --set openai.apiKey="your-api-key-here"

# Option 2: Create secret manually first
kubectl create secret generic openai-secret \
  --from-literal=openai-api-key=your-api-key-here
helm install timeseries-predictor ./helm/timeseries-predictor
```

2. **Customize deployment:**
```bash
# Custom values
helm install timeseries-predictor ./helm/timeseries-predictor \
  --set replicaCount=2 \
  --set resources.requests.memory=128Mi \
  --set cronjob.schedule="0 */4 * * *" \
  --set openai.apiKey="your-api-key-here"
```

3. **Upgrade deployment:**
```bash
helm upgrade timeseries-predictor ./helm/timeseries-predictor \
  --set app.predictionSteps=5
```

### Helm Chart Configuration

Key configuration options in `values.yaml`:

```yaml
# Application settings
app:
  logLevel: "info"
  lookbackWindow: 14
  predictionSteps: 3

# Resource management
resources:
  limits:
    cpu: 500m
    memory: 256Mi
  requests:
    cpu: 100m
    memory: 64Mi

# CronJob for scheduled predictions
cronjob:
  enabled: true
  schedule: "0 */6 * * *"

# Auto-scaling
autoscaling:
  enabled: false
  minReplicas: 1
  maxReplicas: 10
```

### Helm Chart Features

- **Secure by default** - Non-root user, read-only filesystem, dropped capabilities
- **Configurable resources** - CPU/memory limits and requests
- **Auto-scaling support** - HPA with CPU/memory targets
- **CronJob integration** - Scheduled predictions
- **Service Account** - Dedicated RBAC
- **Ingress support** - External access configuration
- **Secret management** - OpenAI API key handling

### Monitoring and Operations

```bash
# Check deployment status
kubectl get pods -n timeseries-predictor

# View application logs
kubectl logs -n timeseries-predictor -l app.kubernetes.io/name=timeseries-predictor

# Check CronJob execution
kubectl get cronjobs -n timeseries-predictor
kubectl get jobs -n timeseries-predictor

# Port forward for local access
kubectl port-forward -n timeseries-predictor svc/timeseries-predictor 8080:8080
```

## Container Security Features

- **Multi-stage build** - Minimal final image size
- **Non-root user** - Runs as user ID 1001
- **Read-only filesystem** - Prevents runtime modifications
- **Dropped capabilities** - Removes unnecessary Linux capabilities
- **Security contexts** - Kubernetes security policies enforced
- **Resource limits** - CPU and memory constraints

## Production Deployment Checklist

- [ ] Set appropriate resource limits based on workload
- [ ] Configure persistent storage if needed for data
- [ ] Set up monitoring and alerting
- [ ] Configure ingress/load balancer for external access
- [ ] Implement proper secret management (e.g., External Secrets Operator)
- [ ] Set up log aggregation
- [ ] Configure backup strategies
- [ ] Test disaster recovery procedures
- [ ] Set up CI/CD pipeline for automated deployments

## Notes

- This demonstrates LLM-powered time series prediction using LangChain Go
- The synthetic data includes realistic trend, seasonality, and noise components
- Predictions leverage GPT-4's pattern recognition capabilities
- Container images are optimized for security and minimal size
- Kubernetes deployments follow security best practices
- Helm charts provide flexible configuration management
- Suitable for research, prototyping, and production environments
- For production use, consider validation against traditional time series methods