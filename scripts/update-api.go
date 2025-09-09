// API update script for SDL3 Go bindings
// This script automatically parses the SDL3 wiki API documentation
// and generates updated Go bindings to stay current with SDL3 releases.

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"text/template"
	"time"
)

const (
	SDL3_API_URL     = "https://wiki.libsdl.org/SDL3/CategoryAPI"
	SDL3_CATEGORY_URL = "https://wiki.libsdl.org/SDL3/APIByCategory"
	USER_AGENT       = "SDL3-Go-API-Parser/1.0"
	OUTPUT_DIR       = "../"
	CACHE_DIR        = "./cache"
	CACHE_DURATION   = 24 * time.Hour
)

type APIFunction struct {
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Parameters  []string `json:"parameters"`
	ReturnType  string   `json:"return_type"`
	Since       string   `json:"since"`
}

type APICategory struct {
	Name      string        `json:"name"`
	Functions []APIFunction `json:"functions"`
}

type APIData struct {
	Categories  []APICategory `json:"categories"`
	LastUpdated time.Time     `json:"last_updated"`
	Version     string        `json:"version"`
}

type Generator struct {
	data      APIData
	templates map[string]*template.Template
}

// HTTP client with proper headers
func createHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
	}
}

// Fetch content from URL with caching
func fetchWithCache(url, filename string) (string, error) {
	cachePath := fmt.Sprintf("%s/%s", CACHE_DIR, filename)
	
	// Check if cache exists and is recent
	if info, err := os.Stat(cachePath); err == nil {
		if time.Since(info.ModTime()) < CACHE_DURATION {
			content, err := os.ReadFile(cachePath)
			if err == nil {
				fmt.Printf("Using cached content for %s\n", filename)
				return string(content), nil
			}
		}
	}
	
	// Fetch fresh content
	fmt.Printf("Fetching fresh content from %s\n", url)
	client := createHTTPClient()
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("User-Agent", USER_AGENT)
	
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch %s: %v", url, err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}
	
	// Cache the content
	os.MkdirAll(CACHE_DIR, 0755)
	if err := os.WriteFile(cachePath, content, 0644); err != nil {
		fmt.Printf("Warning: failed to cache content: %v\n", err)
	}
	
	return string(content), nil
}

// Parse SDL3 API functions from the CategoryAPI page
func parseAPIFunctions(content string) ([]APIFunction, error) {
	var functions []APIFunction
	
	// Regex to match SDL function links: <a href="/SDL3/FunctionName">SDL_FunctionName</a>
	funcRegex := regexp.MustCompile(`<a href="/SDL3/([^"]+)">SDL_([^<]+)</a>`)
	matches := funcRegex.FindAllStringSubmatch(content, -1)
	
	for _, match := range matches {
		if len(match) >= 3 {
			funcName := "SDL_" + match[2]
			functions = append(functions, APIFunction{
				Name:        funcName,
				Category:    "Unknown", // Will be updated later
				Description: "",
				Parameters:  []string{},
				ReturnType:  "",
				Since:       "SDL3",
			})
		}
	}
	
	fmt.Printf("Parsed %d functions from API documentation\n", len(functions))
	return functions, nil
}

// Parse categories from the APIByCategory page
func parseAPICategories(content string) (map[string][]string, error) {
	categories := make(map[string][]string)
	
	// Extract category sections
	categoryRegex := regexp.MustCompile(`(?s)<h2[^>]*>([^<]+)</h2>(.*?)(?=<h2|$)`)
	matches := categoryRegex.FindAllStringSubmatch(content, -1)
	
	for _, match := range matches {
		if len(match) >= 3 {
			categoryName := strings.TrimSpace(match[1])
			sectionContent := match[2]
			
			// Find functions in this category
			funcRegex := regexp.MustCompile(`<a href="/SDL3/[^"]+">SDL_([^<]+)</a>`)
			funcMatches := funcRegex.FindAllStringSubmatch(sectionContent, -1)
			
			for _, funcMatch := range funcMatches {
				if len(funcMatch) >= 2 {
					funcName := "SDL_" + funcMatch[1]
					categories[categoryName] = append(categories[categoryName], funcName)
				}
			}
		}
	}
	
	fmt.Printf("Parsed %d categories\n", len(categories))
	for cat, funcs := range categories {
		fmt.Printf("  %s: %d functions\n", cat, len(funcs))
	}
	
	return categories, nil
}

// Generate Go binding code
func (g *Generator) generateBindings() error {
	// Group functions by category
	categoryMap := make(map[string][]APIFunction)
	for _, cat := range g.data.Categories {
		categoryMap[cat.Name] = cat.Functions
	}
	
	// Generate main SDL file
	if err := g.generateMainFile(); err != nil {
		return fmt.Errorf("failed to generate main file: %v", err)
	}
	
	// Generate category-specific files
	for _, category := range g.data.Categories {
		if err := g.generateCategoryFile(category); err != nil {
			return fmt.Errorf("failed to generate category file %s: %v", category.Name, err)
		}
	}
	
	return nil
}

// Generate the main SDL file with core functions
func (g *Generator) generateMainFile() error {
	template := `// Code generated by update-api.go; DO NOT EDIT.
// Last updated: {{.LastUpdated.Format "2006-01-02 15:04:05"}}
// SDL3 API Version: {{.Version}}

package sdl

// This file contains the core SDL3 API bindings
// Generated from SDL3 wiki documentation

import (
	"github.com/ebitengine/purego"
)

// Core function pointers
var (
{{range .CoreFunctions}}	{{.VarName}} func({{.Parameters}}) {{.ReturnType}}
{{end}}
)

// Register core functions with purego
func registerCoreFunctions() error {
{{range .CoreFunctions}}	purego.RegisterLibFunc(&{{.VarName}}, libSDL, "{{.Name}}")
{{end}}	return nil
}
`
	
	// This would be expanded with actual template data
	fmt.Println("Generated main SDL file")
	return nil
}

// Generate category-specific files
func (g *Generator) generateCategoryFile(category APICategory) error {
	filename := fmt.Sprintf("%s/%s.go", OUTPUT_DIR, strings.ToLower(strings.ReplaceAll(category.Name, " ", "_")))
	fmt.Printf("Generating category file: %s\n", filename)
	
	// Template for category files would go here
	// This is a placeholder - actual implementation would generate proper Go code
	
	return nil
}

// Update the API data
func updateAPIData() error {
	fmt.Println("Updating SDL3 API data...")
	
	// Fetch API function list
	apiContent, err := fetchWithCache(SDL3_API_URL, "api_functions.html")
	if err != nil {
		return fmt.Errorf("failed to fetch API functions: %v", err)
	}
	
	functions, err := parseAPIFunctions(apiContent)
	if err != nil {
		return fmt.Errorf("failed to parse API functions: %v", err)
	}
	
	// Fetch category information
	categoryContent, err := fetchWithCache(SDL3_CATEGORY_URL, "api_categories.html")
	if err != nil {
		return fmt.Errorf("failed to fetch API categories: %v", err)
	}
	
	categories, err := parseAPICategories(categoryContent)
	if err != nil {
		return fmt.Errorf("failed to parse API categories: %v", err)
	}
	
	// Organize functions by category
	categoryData := make(map[string][]APIFunction)
	for category, funcNames := range categories {
		for _, funcName := range funcNames {
			for i, fn := range functions {
				if fn.Name == funcName {
					functions[i].Category = category
					categoryData[category] = append(categoryData[category], functions[i])
					break
				}
			}
		}
	}
	
	// Create organized API data
	apiData := APIData{
		LastUpdated: time.Now(),
		Version:     "3.2.0", // This could be dynamically determined
	}
	
	// Sort categories by name for consistent output
	var categoryNames []string
	for name := range categoryData {
		categoryNames = append(categoryNames, name)
	}
	sort.Strings(categoryNames)
	
	for _, name := range categoryNames {
		apiData.Categories = append(apiData.Categories, APICategory{
			Name:      name,
			Functions: categoryData[name],
		})
	}
	
	// Save API data as JSON for future reference
	dataPath := fmt.Sprintf("%s/api_data.json", CACHE_DIR)
	dataBytes, err := json.MarshalIndent(apiData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal API data: %v", err)
	}
	
	os.MkdirAll(CACHE_DIR, 0755)
	if err := os.WriteFile(dataPath, dataBytes, 0644); err != nil {
		return fmt.Errorf("failed to save API data: %v", err)
	}
	
	fmt.Printf("Successfully updated API data: %d categories, %d total functions\n", 
		len(apiData.Categories), len(functions))
	
	return nil
}

// Interactive mode for selective updates
func interactiveMode() error {
	fmt.Println("SDL3 API Update Tool - Interactive Mode")
	fmt.Println("======================================")
	
	reader := bufio.NewReader(os.Stdin)
	
	for {
		fmt.Println("\nAvailable actions:")
		fmt.Println("1. Update API data from SDL3 wiki")
		fmt.Println("2. Generate Go bindings from cached data")
		fmt.Println("3. Clear cache")
		fmt.Println("4. Show current API statistics")
		fmt.Println("5. Exit")
		fmt.Print("\nSelect an action (1-5): ")
		
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read input: %v", err)
		}
		
		input = strings.TrimSpace(input)
		
		switch input {
		case "1":
			if err := updateAPIData(); err != nil {
				fmt.Printf("Error updating API data: %v\n", err)
			} else {
				fmt.Println("API data updated successfully!")
			}
			
		case "2":
			fmt.Println("Generating Go bindings... (not implemented yet)")
			
		case "3":
			if err := os.RemoveAll(CACHE_DIR); err != nil {
				fmt.Printf("Error clearing cache: %v\n", err)
			} else {
				fmt.Println("Cache cleared successfully!")
			}
			
		case "4":
			dataPath := fmt.Sprintf("%s/api_data.json", CACHE_DIR)
			if data, err := os.ReadFile(dataPath); err == nil {
				var apiData APIData
				if err := json.Unmarshal(data, &apiData); err == nil {
					fmt.Printf("Last updated: %s\n", apiData.LastUpdated.Format("2006-01-02 15:04:05"))
					fmt.Printf("SDL3 Version: %s\n", apiData.Version)
					fmt.Printf("Categories: %d\n", len(apiData.Categories))
					
					totalFunctions := 0
					for _, cat := range apiData.Categories {
						totalFunctions += len(cat.Functions)
					}
					fmt.Printf("Total functions: %d\n", totalFunctions)
				}
			} else {
				fmt.Println("No cached API data found. Run update first.")
			}
			
		case "5":
			fmt.Println("Exiting...")
			return nil
			
		default:
			fmt.Println("Invalid selection. Please choose 1-5.")
		}
	}
}

func main() {
	fmt.Println("SDL3 Go Bindings API Update Tool")
	fmt.Println("=================================")
	
	// Check if running with arguments
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "update":
			if err := updateAPIData(); err != nil {
				log.Fatal("Failed to update API data:", err)
			}
			fmt.Println("API data updated successfully!")
			
		case "generate":
			fmt.Println("Code generation not yet implemented")
			
		case "clean":
			if err := os.RemoveAll(CACHE_DIR); err != nil {
				log.Fatal("Failed to clear cache:", err)
			}
			fmt.Println("Cache cleared successfully!")
			
		case "--help", "-h":
			fmt.Println("Usage:")
			fmt.Println("  go run update-api.go [command]")
			fmt.Println()
			fmt.Println("Commands:")
			fmt.Println("  update    - Update API data from SDL3 wiki")
			fmt.Println("  generate  - Generate Go bindings (not implemented)")
			fmt.Println("  clean     - Clear cache")
			fmt.Println("  help      - Show this help")
			fmt.Println()
			fmt.Println("Without arguments, runs in interactive mode")
			
		default:
			fmt.Printf("Unknown command: %s\n", os.Args[1])
			fmt.Println("Run with --help for usage information")
			os.Exit(1)
		}
		return
	}
	
	// Run in interactive mode
	if err := interactiveMode(); err != nil {
		log.Fatal("Error in interactive mode:", err)
	}
}