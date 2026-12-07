package geo

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/anggiedimasta/geo-auditor/internal/model/geo"
	repo "github.com/anggiedimasta/geo-auditor/internal/repository/geo"
)

type AuditUsecase interface {
	Audit(url string) (*geo.GeoReport, error)
}

type auditUsecase struct {
	fetcher repo.FetcherRepository
}

func NewAuditUsecase(fetcher repo.FetcherRepository) AuditUsecase {
	return &auditUsecase{fetcher: fetcher}
}

var aiBots = []string{"GPTBot", "ClaudeBot", "PerplexityBot", "OAI-SearchBot", "Claude-Web", "anthropic-ai"}

func (u *auditUsecase) Audit(rawURL string) (*geo.GeoReport, error) {
	baseURL := repo.NormalizeURL(rawURL)

	html, _ := u.fetcher.FetchHTML(baseURL)
	robots, _ := u.fetcher.FetchText(baseURL, "/robots.txt")
	llms, _ := u.fetcher.FetchText(baseURL, "/llms.txt")

	checks := runChecks(html, robots, llms, baseURL)

	// Build categories
	categoryNames := []string{"AI Readiness", "Structured Data", "Technical SEO", "Content Structure"}
	categories := make([]geo.GeoCategory, 0, len(categoryNames))
	for _, name := range categoryNames {
		catChecks := make([]geo.GeoCheck, 0)
		for _, c := range checks {
			if c.Category == name {
				catChecks = append(catChecks, c)
			}
		}
		score := 0
		maxScore := 0
		for _, c := range catChecks {
			maxScore += c.Weight
			if c.Passed {
				score += c.Weight
			}
		}
		pct := 0
		if maxScore > 0 {
			pct = score * 100 / maxScore
		}
		categories = append(categories, geo.GeoCategory{
			Name:       name,
			Score:      score,
			MaxScore:   maxScore,
			Percentage: pct,
			Checks:     catChecks,
		})
	}

	maxScore := 0
	score := 0
	for _, c := range checks {
		maxScore += c.Weight
		if c.Passed {
			score += c.Weight
		}
	}
	pct := 0
	if maxScore > 0 {
		pct = score * 100 / maxScore
	}

	fixes := make([]string, 0)
	// Sort by priority
	priorityOrder := map[string]int{"high": 0, "medium": 1, "low": 2}
	sortedChecks := make([]geo.GeoCheck, len(checks))
	copy(sortedChecks, checks)
	// simple sort
	for i := range sortedChecks {
		for j := i + 1; j < len(sortedChecks); j++ {
			if !sortedChecks[i].Passed && sortedChecks[j].Passed {
				continue
			}
			if sortedChecks[i].Passed {
				continue
			}
			if priorityOrder[sortedChecks[j].Priority] < priorityOrder[sortedChecks[i].Priority] {
				sortedChecks[i], sortedChecks[j] = sortedChecks[j], sortedChecks[i]
			}
		}
	}
	for _, c := range sortedChecks {
		if !c.Passed {
			fixes = append(fixes, fmt.Sprintf("[%s] %s: %s", strings.ToUpper(c.Priority), c.Name, c.Detail))
		}
	}

	return &geo.GeoReport{
		URL:        baseURL,
		Score:      score,
		MaxScore:   maxScore,
		Percentage: pct,
		Grade:      calculateGrade(pct),
		Categories: categories,
		Checks:     checks,
		Fixes:      fixes,
	}, nil
}

func calculateGrade(pct int) string {
	if pct >= 90 {
		return "A+"
	}
	if pct >= 80 {
		return "A"
	}
	if pct >= 70 {
		return "B"
	}
	if pct >= 60 {
		return "C"
	}
	if pct >= 50 {
		return "D"
	}
	return "F"
}

func runChecks(html, robots, llms string, baseURL string) []geo.GeoCheck {
	checks := make([]geo.GeoCheck, 0)

	// === AI Readiness (25 pts) ===
	checks = append(checks, mkCheck("robots.txt exists", robots != "", 3, boolDetail(robots != "", "robots.txt found", "No robots.txt found. Create one at /robots.txt"), "AI Readiness", "medium", "Create a robots.txt file in your public directory."))

	allowed := []string{}
	if robots != "" {
		for _, bot := range aiBots {
			re := regexp.MustCompile(`(?i)User-agent:\s*` + bot + `\s*\nAllow:\s*/`)
			if re.MatchString(robots) {
				allowed = append(allowed, bot)
			}
		}
	}
	missingBots := []string{}
	for _, b := range aiBots {
		found := false
		for _, a := range allowed {
			if a == b {
				found = true
				break
			}
		}
		if !found {
			missingBots = append(missingBots, b)
		}
	}
	passed := len(allowed) >= 3
	detail := ""
	if passed {
		detail = fmt.Sprintf("%d/%d AI bots allowed: %s", len(allowed), len(aiBots), strings.Join(allowed, ", "))
	} else {
		detail = fmt.Sprintf("Only %d/%d allowed. Missing: %s", len(allowed), len(aiBots), strings.Join(missingBots, ", "))
	}
	howToFix := ""
	if !passed {
		fixes := make([]string, 0, len(missingBots))
		for _, b := range missingBots {
			fixes = append(fixes, fmt.Sprintf("User-agent: %s\nAllow: /", b))
		}
		howToFix = "Add to robots.txt:\n" + strings.Join(fixes, "\n")
	}
	checks = append(checks, mkCheck("AI crawlers allowed in robots.txt", passed, 10, detail, "AI Readiness", "high", howToFix))

	checks = append(checks, mkCheck("llms.txt exists", llms != "", 5, strDetail(llms != "", fmt.Sprintf("llms.txt found (%d chars)", len(llms)), "No llms.txt found. Create one at /llms.txt"), "AI Readiness", "high", "Create an llms.txt file. See https://llmstxt.org for the spec."))

	hasTitle := llms != "" && regexp.MustCompile(`(?m)^#\s+.+`).MatchString(llms)
	checks = append(checks, mkCheck("llms.txt has title (# heading)", hasTitle, 2, boolDetail(hasTitle, "Title found in llms.txt", "llms.txt missing # title heading"), "AI Readiness", "medium", "Add a top-level heading: # Your Site Name"))

	hasDesc := llms != "" && len(llms) > 50
	checks = append(checks, mkCheck("llms.txt has description", hasDesc, 2, boolDetail(hasDesc, fmt.Sprintf("Description found (%d chars)", len(llms)), "llms.txt too short or missing description"), "AI Readiness", "medium", "Add a description blockquote: > Your site description here."))

	hasPages := llms != "" && regexp.MustCompile(`(?i)## (Key Pages|Pages|Links)`).MatchString(llms)
	checks = append(checks, mkCheck("llms.txt lists key pages", hasPages, 3, boolDetail(hasPages, "Key pages section found", "llms.txt missing key pages section"), "AI Readiness", "low", "Add a \"## Key Pages\" section listing important URLs."))

	// === Structured Data (20 pts) ===
	ldRe := regexp.MustCompile(`(?i)<script[^>]*type=["']application/ld\+json["'][^>]*>([\s\S]*?)</script>`)
	ldMatches := ldRe.FindAllString(html, -1)
	hasLD := len(ldMatches) > 0
	checks = append(checks, mkCheck("JSON-LD structured data present", hasLD, 10, countDetail(hasLD, fmt.Sprintf("%d JSON-LD block(s) found", len(ldMatches)), "No JSON-LD found. Add schema.org markup."), "Structured Data", "high", "Add <script type=\"application/ld+json\"> with Organization, FAQ, or Service schema. See https://schema.org"))

	hasOrg := false
	for _, m := range ldMatches {
		if strings.Contains(m, `"Organization"`) || strings.Contains(m, `"WebSite"`) {
			hasOrg = true
			break
		}
	}
	checks = append(checks, mkCheck("Organization/WebSite schema", hasOrg, 5, boolDetail(hasOrg, "Organization or WebSite schema found", "No Organization/WebSite schema. Add for brand identity."), "Structured Data", "medium", "Add JSON-LD: {\"@type\": \"Organization\", \"name\": \"Your Org\", \"url\": \"https://yoursite.com\"}"))

	hasFaqSchema := false
	for _, m := range ldMatches {
		if strings.Contains(m, `"FAQPage"`) {
			hasFaqSchema = true
			break
		}
	}
	checks = append(checks, mkCheck("FAQPage schema", hasFaqSchema, 5, boolDetail(hasFaqSchema, "FAQPage schema found", "No FAQPage schema. Add for Q&A rich results."), "Structured Data", "low", "Add JSON-LD: {\"@type\": \"FAQPage\", \"mainEntity\": [{\"@type\": \"Question\", \"name\": \"...\", \"acceptedAnswer\": {\"@type\": \"Answer\", \"text\": \"...\"}}]}"))

	// === Technical SEO (20 pts) ===
	hasTitleTag := regexp.MustCompile(`(?i)<title[^>]*>.+</title>`).MatchString(html)
	checks = append(checks, mkCheck("Title tag present", hasTitleTag, 3, boolDetail(hasTitleTag, "Title tag found", "No <title> tag found"), "Technical SEO", "high", "Add <title>Your Page Title</title> in <head>."))

	hasMetaDesc := regexp.MustCompile(`(?i)<meta[^>]*name=["']description["'][^>]*content=["'].+["']`).MatchString(html)
	checks = append(checks, mkCheck("Meta description present", hasMetaDesc, 3, boolDetail(hasMetaDesc, "Meta description found", "No meta description found"), "Technical SEO", "high", "Add <meta name=\"description\" content=\"Your description (150-160 chars)\" />"))

	hasOgTitle := regexp.MustCompile(`(?i)<meta[^>]*property=["']og:title["']`).MatchString(html)
	checks = append(checks, mkCheck("Open Graph title (og:title)", hasOgTitle, 2, boolDetail(hasOgTitle, "og:title found", "Missing og:title"), "Technical SEO", "medium", "Add <meta property=\"og:title\" content=\"Your Title\" />"))

	hasOgDesc := regexp.MustCompile(`(?i)<meta[^>]*property=["']og:description["']`).MatchString(html)
	checks = append(checks, mkCheck("Open Graph description (og:description)", hasOgDesc, 2, boolDetail(hasOgDesc, "og:description found", "Missing og:description"), "Technical SEO", "medium", "Add <meta property=\"og:description\" content=\"Your description\" />"))

	hasCanonical := regexp.MustCompile(`(?i)<link[^>]*rel=["']canonical["']`).MatchString(html)
	checks = append(checks, mkCheck("Canonical URL", hasCanonical, 2, boolDetail(hasCanonical, "Canonical link found", "Missing canonical URL"), "Technical SEO", "medium", "Add <link rel=\"canonical\" href=\"https://yoursite.com/page\" />"))

	isHttps := strings.HasPrefix(baseURL, "https://")
	checks = append(checks, mkCheck("HTTPS enabled", isHttps, 3, boolDetail(isHttps, "Site uses HTTPS", "Site does not use HTTPS"), "Technical SEO", "high", "Enable HTTPS with an SSL certificate."))

	hasSitemap := strings.Contains(robots, "Sitemap:")
	checks = append(checks, mkCheck("Sitemap referenced in robots.txt", hasSitemap, 5, boolDetail(hasSitemap, "Sitemap found in robots.txt", "No sitemap reference in robots.txt"), "Technical SEO", "medium", "Add \"Sitemap: https://yoursite.com/sitemap.xml\" to robots.txt"))

	// === Content Structure (15 pts) ===
	h1Count := len(regexp.MustCompile(`(?i)<h1[^>]*>`).FindAllString(html, -1))
	checks = append(checks, mkCheck("Single H1 tag", h1Count == 1, 5, intDetail(h1Count == 1, "Exactly 1 H1 found", fmt.Sprintf("Found %d H1(s). Aim for exactly 1.", h1Count)), "Content Structure", "high", "Ensure each page has exactly one <h1> tag."))

	h2Count := len(regexp.MustCompile(`(?i)<h2[^>]*>`).FindAllString(html, -1))
	checks = append(checks, mkCheck("Multiple H2 sections (2+)", h2Count >= 2, 5, intDetail(h2Count >= 2, fmt.Sprintf("%d H2s found", h2Count), fmt.Sprintf("Only %d H2(s). Aim for 2+.", h2Count)), "Content Structure", "medium", "Add <h2> sections to structure your content."))

	hasFaq := regexp.MustCompile(`(?i)faq|frequently asked|pertanyaan yang sering`).MatchString(html)
	checks = append(checks, mkCheck("FAQ section present", hasFaq, 5, boolDetail(hasFaq, "FAQ section detected", "No FAQ found. Add Q&A pairs for AI extraction."), "Content Structure", "medium", "Add an FAQ section with clear question-answer pairs."))

	return checks
}

// Helper functions
func mkCheck(name string, passed bool, weight int, detail, category, priority, howToFix string) geo.GeoCheck {
	return geo.GeoCheck{
		Name:     name,
		Passed:   passed,
		Weight:   weight,
		Detail:   detail,
		Category: category,
		Priority: priority,
		HowToFix: howToFix,
	}
}

func boolDetail(passed bool, passMsg, failMsg string) string {
	if passed {
		return passMsg
	}
	return failMsg
}

func strDetail(passed bool, passMsg, failMsg string) string {
	if passed {
		return passMsg
	}
	return failMsg
}

func countDetail(passed bool, passMsg, failMsg string) string {
	if passed {
		return passMsg
	}
	return failMsg
}

func intDetail(passed bool, passMsg, failMsg string) string {
	if passed {
		return passMsg
	}
	return failMsg
}
