package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Film is one title in a classic-cinema archive catalog.
type Film struct {
	Title       string  `json:"title"`
	Year        int     `json:"year"`
	Director    string  `json:"director"`
	Country     string  `json:"country"`
	Genre       string  `json:"genre"`
	DurationMin int     `json:"duration_min"`
	CopyState   string  `json:"copy_state"` // excellent|good|fair|fragile|critical
	Importance  float64 `json:"importance"` // 0..10, curator-assigned
}

type CurateRequest struct {
	BudgetMinutes int    `json:"budget_minutes"`
	Films         []Film `json:"films"`
}

type ProgramItem struct {
	Film
	Decade int     `json:"decade"`
	Score  float64 `json:"score"` // greedy value at pick time
	Note   string  `json:"note"`
}

type DecadeNote struct {
	Decade    int    `json:"decade"`
	InCatalog int    `json:"in_catalog"`
	InProgram int    `json:"in_program"`
	Note      string `json:"note"`
}

type RestorationItem struct {
	Title      string  `json:"title"`
	Year       int     `json:"year"`
	CopyState  string  `json:"copy_state"`
	Importance float64 `json:"importance"`
	Priority   float64 `json:"priority"`
}

type Curation struct {
	BudgetMinutes    int               `json:"budget_minutes"`
	UsedMinutes      int               `json:"used_minutes"`
	RemainingMinutes int               `json:"remaining_minutes"`
	CatalogSize      int               `json:"catalog_size"`
	Program          []ProgramItem     `json:"program"` // chronological screening order
	DecadesCovered   []int             `json:"decades_covered"`
	GenresCovered    []string          `json:"genres_covered"`
	CountriesCovered []string          `json:"countries_covered"`
	MeanImportance   float64           `json:"mean_importance"`
	DiversityScore   float64           `json:"diversity_score"`
	DecadeNotes      []DecadeNote      `json:"decade_notes"`
	MissingDecades   []int             `json:"missing_decades"`
	MissingGenres    []string          `json:"missing_genres"`
	ThinDecades      []int             `json:"thin_decades"`
	RestorationQueue []RestorationItem `json:"restoration_queue"`
}

// CanonicalGenres is the reference shelf used for gap detection.
var CanonicalGenres = []string{"adventure", "animation", "comedy", "documentary", "drama", "horror", "musical", "noir", "romance", "western"}

var copySeverity = map[string]int{"excellent": 0, "good": 1, "fair": 2, "fragile": 3, "critical": 4}

func Decade(year int) int { return year / 10 * 10 }

func Validate(req CurateRequest) error {
	if req.BudgetMinutes <= 0 {
		return fmt.Errorf("budget_minutes must be positive")
	}
	if len(req.Films) == 0 {
		return fmt.Errorf("films must not be empty")
	}
	seen := map[string]bool{}
	for i, f := range req.Films {
		if strings.TrimSpace(f.Title) == "" || strings.TrimSpace(f.Director) == "" ||
			strings.TrimSpace(f.Country) == "" || strings.TrimSpace(f.Genre) == "" {
			return fmt.Errorf("film %d: title, director, country and genre are required", i)
		}
		if f.Year < 1888 || f.Year > 2026 {
			return fmt.Errorf("film %q: year %d out of range 1888-2026", f.Title, f.Year)
		}
		if f.DurationMin <= 0 {
			return fmt.Errorf("film %q: duration_min must be positive", f.Title)
		}
		if f.Importance < 0 || f.Importance > 10 {
			return fmt.Errorf("film %q: importance must be 0-10", f.Title)
		}
		if _, ok := copySeverity[strings.ToLower(f.CopyState)]; !ok {
			return fmt.Errorf("film %q: copy_state must be excellent|good|fair|fragile|critical", f.Title)
		}
		key := strings.ToLower(f.Title) + "|" + fmt.Sprint(f.Year)
		if seen[key] {
			return fmt.Errorf("duplicate film %q (%d)", f.Title, f.Year)
		}
		seen[key] = true
	}
	return nil
}

func norm(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// GreedyValue is the documented deterministic heuristic: importance plus
// diversity bonuses for a decade/genre/country not yet in the program,
// discounted by sqrt(duration/90) so the minute budget is respected.
func GreedyValue(f Film, decades map[int]bool, genres, countries map[string]bool) float64 {
	v := f.Importance
	if !decades[Decade(f.Year)] {
		v += 2.5
	}
	if !genres[norm(f.Genre)] {
		v += 2.0
	}
	if !countries[norm(f.Country)] {
		v += 2.0
	}
	return round2(v / math.Sqrt(float64(f.DurationMin)/90.0))
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

// Curate selects a program under the minute budget with the greedy heuristic
// above. Ties: higher importance, earlier year, then title A-Z. The final
// program is presented in chronological screening order.
func Curate(req CurateRequest) (Curation, error) {
	if err := Validate(req); err != nil {
		return Curation{}, err
	}
	films := append([]Film(nil), req.Films...)
	for i := range films {
		films[i].CopyState = norm(films[i].CopyState)
		films[i].Genre = norm(films[i].Genre)
	}
	decades, genres, countries := map[int]bool{}, map[string]bool{}, map[string]bool{}
	picked := map[int]bool{}
	var program []ProgramItem
	used := 0
	for {
		best, bestScore := -1, -1.0
		for i, f := range films {
			if picked[i] || used+f.DurationMin > req.BudgetMinutes {
				continue
			}
			s := GreedyValue(f, decades, genres, countries)
			if best == -1 || s > bestScore ||
				(s == bestScore && (f.Importance > films[best].Importance ||
					(f.Importance == films[best].Importance && (f.Year < films[best].Year ||
						(f.Year == films[best].Year && f.Title < films[best].Title))))) {
				best, bestScore = i, s
			}
		}
		if best == -1 {
			break
		}
		f := films[best]
		picked[best] = true
		used += f.DurationMin
		decades[Decade(f.Year)] = true
		genres[f.Genre] = true
		countries[norm(f.Country)] = true
		program = append(program, ProgramItem{Film: f, Decade: Decade(f.Year), Score: bestScore,
			Note: fmt.Sprintf("%s (%d) — %ds %s from %s, directed by %s; copy %s; importance %.1f/10.",
				f.Title, f.Year, Decade(f.Year), f.Genre, f.Country, f.Director, f.CopyState, f.Importance)})
	}
	sort.SliceStable(program, func(i, j int) bool {
		if program[i].Year != program[j].Year {
			return program[i].Year < program[j].Year
		}
		return program[i].Title < program[j].Title
	})
	if program == nil {
		program = []ProgramItem{}
	}
	c := Curation{BudgetMinutes: req.BudgetMinutes, UsedMinutes: used,
		RemainingMinutes: req.BudgetMinutes - used, CatalogSize: len(films), Program: program}
	for d := range decades {
		c.DecadesCovered = append(c.DecadesCovered, d)
	}
	sort.Ints(c.DecadesCovered)
	for g := range genres {
		c.GenresCovered = append(c.GenresCovered, g)
	}
	sort.Strings(c.GenresCovered)
	seenC := map[string]string{}
	for _, p := range program {
		seenC[norm(p.Country)] = p.Country
	}
	for _, v := range seenC {
		c.CountriesCovered = append(c.CountriesCovered, v)
	}
	sort.Strings(c.CountriesCovered)
	if c.DecadesCovered == nil {
		c.DecadesCovered = []int{}
	}
	if c.GenresCovered == nil {
		c.GenresCovered = []string{}
	}
	if c.CountriesCovered == nil {
		c.CountriesCovered = []string{}
	}
	sum := 0.0
	for _, p := range program {
		sum += p.Importance
	}
	if len(program) > 0 {
		c.MeanImportance = round2(sum / float64(len(program)))
	}
	c.DiversityScore = round2(float64(len(c.DecadesCovered))*2.5 + float64(len(c.GenresCovered))*2 + float64(len(c.CountriesCovered))*2)

	// Decade notes + gaps over the catalog's own span.
	catDec, progDec := map[int]int{}, map[int]int{}
	minD, maxD := Decade(films[0].Year), Decade(films[0].Year)
	catGenres := map[string]bool{}
	for _, f := range films {
		d := Decade(f.Year)
		catDec[d]++
		catGenres[f.Genre] = true
		if d < minD {
			minD = d
		}
		if d > maxD {
			maxD = d
		}
	}
	for _, p := range program {
		progDec[p.Decade]++
	}
	c.MissingDecades, c.ThinDecades = []int{}, []int{}
	for d := minD; d <= maxD; d += 10 {
		c.DecadeNotes = append(c.DecadeNotes, DecadeNote{Decade: d, InCatalog: catDec[d], InProgram: progDec[d],
			Note: fmt.Sprintf("%ds: %d title(s) in catalog, %d in program.", d, catDec[d], progDec[d])})
		if catDec[d] == 0 {
			c.MissingDecades = append(c.MissingDecades, d)
		} else if catDec[d] == 1 {
			c.ThinDecades = append(c.ThinDecades, d)
		}
	}
	c.MissingGenres = []string{}
	for _, g := range CanonicalGenres {
		if !catGenres[g] {
			c.MissingGenres = append(c.MissingGenres, g)
		}
	}
	// Restoration queue: fair/fragile/critical, priority = severity x (1+importance/10).
	c.RestorationQueue = []RestorationItem{}
	for _, f := range films {
		sev := copySeverity[f.CopyState]
		if sev >= 2 {
			c.RestorationQueue = append(c.RestorationQueue, RestorationItem{
				Title: f.Title, Year: f.Year, CopyState: f.CopyState, Importance: f.Importance,
				Priority: round2(float64(sev) * (1 + f.Importance/10))})
		}
	}
	sort.SliceStable(c.RestorationQueue, func(i, j int) bool {
		a, b := c.RestorationQueue[i], c.RestorationQueue[j]
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		if a.Year != b.Year {
			return a.Year < b.Year
		}
		return a.Title < b.Title
	})
	return c, nil
}

// DemoRequest: fixed fictional-ish archive of public-domain classics with
// approximate declared data, reference date 2026-12-17. Offline, deterministic.
func DemoRequest() CurateRequest {
	return CurateRequest{BudgetMinutes: 480, Films: []Film{
		{"A Trip to the Moon", 1902, "Georges Méliès", "France", "adventure", 13, "fragile", 9.5},
		{"The Great Train Robbery", 1903, "Edwin S. Porter", "USA", "western", 12, "fair", 8.0},
		{"Nosferatu", 1922, "F. W. Murnau", "Germany", "horror", 94, "critical", 9.8},
		{"The General", 1926, "Buster Keaton", "USA", "comedy", 67, "good", 9.2},
		{"Metropolis", 1927, "Fritz Lang", "Germany", "drama", 153, "fragile", 9.7},
		{"Modern Times", 1936, "Charlie Chaplin", "USA", "comedy", 87, "good", 9.4},
		{"The Rules of the Game", 1939, "Jean Renoir", "France", "drama", 110, "fair", 9.0},
		{"Casablanca", 1942, "Michael Curtiz", "USA", "romance", 102, "excellent", 9.6},
		{"Bicycle Thieves", 1948, "Vittorio De Sica", "Italy", "drama", 89, "fragile", 9.3},
		{"Singin' in the Rain", 1952, "Stanley Donen", "USA", "musical", 103, "excellent", 9.1},
		{"Seven Samurai", 1954, "Akira Kurosawa", "Japan", "adventure", 207, "good", 9.9},
		{"The 400 Blows", 1959, "François Truffaut", "France", "drama", 99, "fair", 8.8},
		{"Psycho", 1960, "Alfred Hitchcock", "USA", "horror", 109, "excellent", 9.5},
		{"Persona", 1966, "Ingmar Bergman", "Sweden", "drama", 83, "good", 8.9},
	}}
}
