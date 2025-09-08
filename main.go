package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

// TimeSeriesData represents a single data point in time series
type TimeSeriesData struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

// TimeSeriesPredictor handles time series prediction using LangChain
type TimeSeriesPredictor struct {
	llm    llms.Model
	data   []TimeSeriesData
	window int // lookback window for predictions
}

// NewTimeSeriesPredictor creates a new predictor instance
func NewTimeSeriesPredictor(apiKey string, window int) (*TimeSeriesPredictor, error) {
	llm, err := openai.New(
		openai.WithToken(apiKey),
		openai.WithModel("gpt-4"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenAI client: %w", err)
	}

	return &TimeSeriesPredictor{
		llm:    llm,
		data:   make([]TimeSeriesData, 0),
		window: window,
	}, nil
}

// AddDataPoint adds a new data point to the time series
func (tsp *TimeSeriesPredictor) AddDataPoint(timestamp time.Time, value float64) {
	tsp.data = append(tsp.data, TimeSeriesData{
		Timestamp: timestamp,
		Value:     value,
	})
}

// GenerateSampleData creates sample time series data for demonstration
func (tsp *TimeSeriesPredictor) GenerateSampleData(days int) {
	startTime := time.Now().AddDate(0, 0, -days)
	
	for i := 0; i < days; i++ {
		timestamp := startTime.AddDate(0, 0, i)
		// Generate synthetic data with trend and seasonality
		trend := float64(i) * 0.1
		seasonal := 10 * math.Sin(float64(i)*2*math.Pi/7) // Weekly seasonality
		noise := (math.Mod(float64(i*17), 10) - 5) * 2    // Simple pseudo-random noise
		value := 100 + trend + seasonal + noise
		
		tsp.AddDataPoint(timestamp, value)
	}
}

// formatDataForPrompt formats the time series data for LLM input
func (tsp *TimeSeriesPredictor) formatDataForPrompt() string {
	if len(tsp.data) == 0 {
		return "No data available"
	}

	var sb strings.Builder
	sb.WriteString("Time Series Data:\n")
	
	// Use only the last 'window' data points for context
	start := 0
	if len(tsp.data) > tsp.window {
		start = len(tsp.data) - tsp.window
	}
	
	for i := start; i < len(tsp.data); i++ {
		data := tsp.data[i]
		sb.WriteString(fmt.Sprintf("Date: %s, Value: %.2f\n", 
			data.Timestamp.Format("2006-01-02"), data.Value))
	}
	
	return sb.String()
}

// PredictNext predicts the next value(s) in the time series
func (tsp *TimeSeriesPredictor) PredictNext(ctx context.Context, steps int) ([]float64, error) {
	if len(tsp.data) == 0 {
		return nil, fmt.Errorf("no data available for prediction")
	}

	dataPrompt := tsp.formatDataForPrompt()
	
	prompt := fmt.Sprintf(`You are a time series prediction expert. Given the following historical data, predict the next %d values.

%s

Please analyze the data for trends, seasonality, and patterns. Provide your predictions as comma-separated numbers only.

Example response format: 123.45, 124.67, 125.89

Your predictions:`, steps, dataPrompt)

	response, err := llms.GenerateFromSinglePrompt(ctx, tsp.llm, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate prediction: %w", err)
	}

	// Parse the response to extract numerical predictions
	predictions, err := tsp.parsePredictions(response)
	if err != nil {
		return nil, fmt.Errorf("failed to parse predictions: %w", err)
	}

	return predictions, nil
}

// parsePredictions extracts numerical predictions from LLM response
func (tsp *TimeSeriesPredictor) parsePredictions(response string) ([]float64, error) {
	// Clean the response and split by commas
	response = strings.TrimSpace(response)
	parts := strings.Split(response, ",")
	
	predictions := make([]float64, 0, len(parts))
	
	for _, part := range parts {
		part = strings.TrimSpace(part)
		// Remove any non-numeric characters except dots and minus signs
		cleaned := ""
		for _, r := range part {
			if (r >= '0' && r <= '9') || r == '.' || r == '-' {
				cleaned += string(r)
			}
		}
		
		if cleaned == "" {
			continue
		}
		
		value, err := strconv.ParseFloat(cleaned, 64)
		if err != nil {
			continue // Skip invalid numbers
		}
		
		predictions = append(predictions, value)
	}
	
	if len(predictions) == 0 {
		return nil, fmt.Errorf("no valid predictions found in response: %s", response)
	}
	
	return predictions, nil
}

// AnalyzeTrends provides trend analysis using LangChain
func (tsp *TimeSeriesPredictor) AnalyzeTrends(ctx context.Context) (string, error) {
	if len(tsp.data) == 0 {
		return "", fmt.Errorf("no data available for analysis")
	}

	dataPrompt := tsp.formatDataForPrompt()
	
	prompt := fmt.Sprintf(`You are a time series analysis expert. Analyze the following time series data and provide insights about:

1. Overall trend (increasing, decreasing, stable)
2. Seasonality patterns
3. Volatility/variability
4. Any notable patterns or anomalies

%s

Please provide a concise analysis:`, dataPrompt)

	response, err := llms.GenerateFromSinglePrompt(ctx, tsp.llm, prompt)
	if err != nil {
		return "", fmt.Errorf("failed to generate analysis: %w", err)
	}

	return response, nil
}

func main() {
	// Get OpenAI API key from environment variable
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is required")
	}

	// Create predictor with a lookback window of 14 days
	predictor, err := NewTimeSeriesPredictor(apiKey, 14)
	if err != nil {
		log.Fatalf("Failed to create predictor: %v", err)
	}

	// Generate sample data for 30 days
	fmt.Println("Generating sample time series data...")
	predictor.GenerateSampleData(30)

	ctx := context.Background()

	// Display recent data
	fmt.Println("\nRecent Time Series Data:")
	recent := predictor.data[len(predictor.data)-7:] // Last 7 days
	for _, data := range recent {
		fmt.Printf("Date: %s, Value: %.2f\n", 
			data.Timestamp.Format("2006-01-02"), data.Value)
	}

	// Analyze trends
	fmt.Println("\n=== Trend Analysis ===")
	analysis, err := predictor.AnalyzeTrends(ctx)
	if err != nil {
		log.Printf("Failed to analyze trends: %v", err)
	} else {
		fmt.Println(analysis)
	}

	// Make predictions
	fmt.Println("\n=== Predictions ===")
	predictions, err := predictor.PredictNext(ctx, 3)
	if err != nil {
		log.Printf("Failed to make predictions: %v", err)
		return
	}

	fmt.Printf("Predicted next %d values:\n", len(predictions))
	lastDate := predictor.data[len(predictor.data)-1].Timestamp
	for i, pred := range predictions {
		nextDate := lastDate.AddDate(0, 0, i+1)
		fmt.Printf("Date: %s, Predicted Value: %.2f\n", 
			nextDate.Format("2006-01-02"), pred)
	}

	// Calculate simple accuracy metric if we have enough data
	if len(predictor.data) >= 5 {
		fmt.Println("\n=== Validation ===")
		fmt.Println("Note: This is a demonstration. For real validation, you would:")
		fmt.Println("1. Split data into train/test sets")
		fmt.Println("2. Compare predictions against actual values")
		fmt.Println("3. Calculate metrics like RMSE, MAE, MAPE")
	}
}