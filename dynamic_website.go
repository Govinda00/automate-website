package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type OllamaResponse struct {
	Response string `json:"response"`
}

func main() {
	startOllama()

	fmt.Println("🚀 AI Portfolio Generator")
	name := getUserInput("Name or Business: ")
	tagline := getUserInput("Tagline: ")
	services := getUserInput("Services (comma separated): ")
	style := getUserInput("Style (modern, creative, minimalist): ")
	colors := getUserInput("Color scheme (e.g., blue, black and white): ")

	html := generatePortfolioWithFallback(name, tagline, services, style, colors)

	if err := os.WriteFile("index.html", []byte(html), 0644); err != nil {
		log.Fatalf("Write failed: %v", err)
	}

	fmt.Println("✅ HTML written to index.html")
	startServer()
}

func startOllama() {
	cmd := exec.Command("ollama", "serve")
	if err := cmd.Start(); err != nil {
		log.Println("⚠️ Ollama may already be running.")
	}
}

func generatePortfolioWithFallback(name, tagline, services, style, colors string) string {
	aiHTML, err := generateAIPortfolio(name, tagline, services, style, colors)
	if err == nil && len(aiHTML) > 1000 {
		return aiHTML
	}
	log.Println("⚠️ AI failed, using fallback template")
	return fallbackTemplate(name, tagline, services, colors)
}

func generateAIPortfolio(name, tagline, services, style, colors string) (string, error) {
	client := &http.Client{Timeout: 30 * time.Second}

	prompt := fmt.Sprintf(`
You are a professional web developer.

Generate full HTML5 + CSS for a portfolio:
- Header with navigation
- Hero with '%s' and '%s'
- Services section: %s
- About + Contact + Footer
- Use %s color scheme and %s style
- Use flex/grid layout, responsive design
- Add basic CSS animations
Do NOT include <script> tags`, name, tagline, services, colors, style)

	body, _ := json.Marshal(OllamaRequest{
		Model:  "llama3",
		Prompt: prompt,
	})

	resp, err := client.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result OllamaResponse
	all, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(all, &result); err != nil {
		return "", fmt.Errorf("decode failed: %v\nResponse: %s", err, string(all))
	}

	return result.Response, nil
}

func fallbackTemplate(name, tagline, services, color string) string {
	serviceHTML := ""
	for _, s := range strings.Split(services, ",") {
		s = strings.TrimSpace(s)
		serviceHTML += fmt.Sprintf(`
		<div class="service">
			<h3>%s</h3>
			<p>Professional %s services tailored to your needs</p>
		</div>`, s, s)
	}

	colors := getColorScheme(color)
	year := time.Now().Year()

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s - Portfolio</title>
<style>
:root {
	--primary: %s;
	--secondary: %s;
	--accent: %s;
	--text: %s;
	--light: %s;
	--dark: %s;
}
body {
	margin: 0; font-family: sans-serif; background: var(--light); color: var(--text);
}
header {
	background: var(--primary); color: white; padding: 1rem 2rem; display: flex;
	justify-content: space-between; align-items: center;
}
nav a {
	color: white; margin-left: 1rem; text-decoration: none;
}
.hero {
	background: linear-gradient(135deg, var(--primary), var(--secondary));
	color: white; padding: 4rem 2rem; text-align: center;
}
.container { max-width: 1000px; margin: auto; padding: 2rem; }
.services {
	display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
	gap: 1.5rem;
}
.service {
	background: white; border-radius: 8px; padding: 1.5rem;
	box-shadow: 0 4px 8px rgba(0,0,0,0.1); transition: 0.3s ease;
}
.service:hover {
	transform: translateY(-5px); box-shadow: 0 6px 12px rgba(0,0,0,0.2);
}
footer {
	background: var(--dark); color: white; text-align: center;
	padding: 2rem; margin-top: 3rem;
}
@media (max-width: 600px) {
	header { flex-direction: column; align-items: flex-start; }
	nav { margin-top: 1rem; }
}
</style>
</head>
<body>
<header>
	<h1>%s</h1>
	<nav>
		<a href="#services">Services</a>
		<a href="#about">About</a>
		<a href="#contact">Contact</a>
	</nav>
</header>

<section class="hero">
	<h2>%s</h2>
	<p id="tagline">%s</p>
</section>

<div class="container">
	<section id="services">
		<h2>Professional Services</h2>
		<div class="services">
			%s
		</div>
	</section>

	<section id="about">
		<h2>About</h2>
		<p>Professional portfolio site built using Go and Ollama AI.</p>
	</section>

	<section id="contact">
		<h2>Contact</h2>
		<p>Email: contact@example.com | Phone: (123) 456-7890</p>
	</section>
</div>

<footer>
	<p>&copy; %d %s. All rights reserved.</p>
</footer>

<script>
// Smooth scroll
document.querySelectorAll('a[href^="#"]').forEach(anchor => {
	anchor.addEventListener('click', function(e) {
		e.preventDefault();
		document.querySelector(this.getAttribute('href')).scrollIntoView({ behavior: 'smooth' });
	});
});

// Typewriter effect
const txt = document.getElementById("tagline").innerText;
let i = 0;
document.getElementById("tagline").innerText = "";
function typeEffect() {
	if (i < txt.length) {
		document.getElementById("tagline").innerText += txt.charAt(i++);
		setTimeout(typeEffect, 60);
	}
}
typeEffect();
</script>
</body>
</html>`, name, colors.primary, colors.secondary, colors.accent, colors.text, colors.light, colors.dark,
		name, tagline, tagline, serviceHTML, year, name)
}

func getColorScheme(pref string) struct {
	primary, secondary, accent, text, light, dark string
} {
	switch strings.ToLower(pref) {
	case "black and white":
		return struct{ primary, secondary, accent, text, light, dark string }{
			"#000000", "#333333", "#666666", "#ffffff", "#f4f4f4", "#000000",
		}
	case "blue":
		return struct{ primary, secondary, accent, text, light, dark string }{
			"#1e3a8a", "#3b82f6", "#60a5fa", "#1f2937", "#f9fafb", "#111827",
		}
	default:
		return struct{ primary, secondary, accent, text, light, dark string }{
			"#2563eb", "#1e40af", "#3b82f6", "#1f2937", "#f9fafb", "#111827",
		}
	}
}

func startServer() {
	fs := http.FileServer(http.Dir("."))
	http.Handle("/", fs)

	port := ":8080"
	fmt.Printf("🌐 Visit http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

func getUserInput(prompt string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}
