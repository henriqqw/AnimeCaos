package domain

import (
	"context"
	"strconv"
)

type Anime struct {
	ID            string                `json:"id"`
	Provider      string                `json:"provider"`
	Title         string                `json:"title"`
	Titles        []string              `json:"titles"`
	PrimaryTitles []string              `json:"-"`
	Variants      []Anime               `json:"variants,omitempty"`
	URL           string                `json:"url"`
	Cover         string                `json:"cover"`
	Banner        string                `json:"banner"`
	Description   string                `json:"description"`
	Audio         string                `json:"audio"`
	Status        string                `json:"status"`
	Score         float64               `json:"score"`
	Year          int                   `json:"year"`
	Format        string                `json:"format"`
	MatchScore    float64               `json:"-"`
	SearchGroupID int                   `json:"-"`
	EpisodeCount  int                   `json:"episodeCount"`
	AniListID     int                   `json:"anilistId"`
	MALID         int                   `json:"malId"`
	Season        int                   `json:"season"`
	Availability  *PlaybackAvailability `json:"availability,omitempty"`
}

// PlaybackAvailability is a short-lived summary of a successful first-episode
// preflight. It intentionally contains no stream URLs or request headers.
type PlaybackAvailability struct {
	MaxHeight       int      `json:"maxHeight"`
	Quality         string   `json:"quality"`
	SourcesVerified []string `json:"sourcesVerified"`
	SampleEpisode   string   `json:"sampleEpisode"`
}

func (a Anime) Key() string { return a.Provider + ":" + a.ID }

type Episode struct {
	ID       string  `json:"id"`
	AnimeID  string  `json:"animeId"`
	Provider string  `json:"provider"`
	Title    string  `json:"title"`
	Number   float64 `json:"number"`
	Season   int     `json:"season"`
	URL      string  `json:"url"`
	Audio    string  `json:"audio"`
}

func (e Episode) Key() string { return e.Provider + ":" + e.ID }

type Stream struct {
	URL       string            `json:"url"`
	Kind      string            `json:"kind"`
	Audio     string            `json:"audio"`
	Qualities []string          `json:"qualities"`
	Source    string            `json:"source,omitempty"`
	Height    int               `json:"height,omitempty"`
	Bandwidth int               `json:"bandwidth,omitempty"`
	Headers   map[string]string `json:"headers"`
	Offline   bool              `json:"offline"`
}
type SearchResult struct {
	Items    []Anime  `json:"items"`
	Page     int      `json:"page"`
	HasNext  bool     `json:"hasNext"`
	Warnings []string `json:"warnings"`
}
type Detail struct {
	Anime    Anime     `json:"anime"`
	Episodes []Episode `json:"episodes"`
}
type AnimeProvider interface {
	Name() string
	Search(context.Context, string, int) (SearchResult, error)
	Details(context.Context, Anime) (Detail, error)
	Resolve(context.Context, Episode) ([]Stream, error)
}
type History struct {
	Anime        Anime   `json:"anime"`
	Episode      Episode `json:"episode"`
	Position     float64 `json:"position"`
	Updated      int64   `json:"updated"`
	LegacyIndex  int     `json:"legacyIndex"`
	NeedsResolve bool    `json:"needsResolve"`
}
type Settings struct {
	UIScale      float64 `json:"uiScale"`
	Theme        string  `json:"theme"`
	PlayerMode   string  `json:"playerMode"`
	PlayerPath   string  `json:"playerPath"`
	DownloadsDir string  `json:"downloadsDir"`
	Concurrent   int     `json:"concurrent"`
	AutoClose    bool    `json:"autoClose"`
	AutoCloseMS  int     `json:"autoCloseMs"`
	Autoplay     bool    `json:"autoplay"`
	SkipMode     string  `json:"skipMode"` // "ask", "auto" or "off": docs/specs/skip-intro.md
	Audio        string  `json:"audio"`
	Discord      bool    `json:"discord"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	X            int     `json:"x"`
	Y            int     `json:"y"`
}
type Manga struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Cover       string   `json:"cover"`
	Banner      string   `json:"banner,omitempty"`
	Status      string   `json:"status"`
	Languages   []string `json:"languages"`
}
type MangaCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type MangaDiscovery struct {
	Featured        []Manga         `json:"featured"`
	Popular         []Manga         `json:"popular"`
	RecentlyUpdated []Manga         `json:"recentlyUpdated"`
	Publishing      []Manga         `json:"publishing"`
	Categories      []MangaCategory `json:"categories"`
	Warning         string          `json:"warning"`
}
type Chapter struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Number   string `json:"number"`
	Volume   string `json:"volume"`
	Language string `json:"language"`
	Pages    int    `json:"pages"`
	Group    string `json:"group,omitempty"`
}
type MangaProgress struct {
	Manga   Manga   `json:"manga"`
	Chapter Chapter `json:"chapter"`
	Page    int     `json:"page"`
	Updated int64   `json:"updated"`
}

// ReadingActivity is the manga page on screen in the reader, for the Discord
// presence. Chapter is the label the reader shows ("Cap. 12"); Cover is the
// https cover URL, never a data URL.
type ReadingActivity struct {
	Title   string `json:"title"`
	Chapter string `json:"chapter"`
	Cover   string `json:"cover"`
	Page    int    `json:"page"` // 0-based, as in MangaProgress
	Pages   int    `json:"pages"`
}
type Download struct {
	Manga   *Manga   `json:"manga,omitempty"`
	Chapter *Chapter `json:"chapter,omitempty"`
	ID      string   `json:"id"`
	Anime   Anime    `json:"anime"`
	Episode Episode  `json:"episode"`
	Status  string   `json:"status"`
	Percent float64  `json:"percent"`
	Speed   string   `json:"speed"`
	ETA     string   `json:"eta"`
	Error   string   `json:"error"`
	Path    string   `json:"path"`
	Kind    string   `json:"kind"`
}
type LocalFile struct {
	Path    string  `json:"path"`
	Title   string  `json:"title"`
	Episode float64 `json:"episode"`
	Size    int64   `json:"size"`
	Cover   string  `json:"cover"`
	Kind    string  `json:"kind"`
}

// BackupSummary says what a backup export wrote: the file and how many entries
// of each list went into it. Skipped counts entries that could not be read and
// stayed out.
type BackupSummary struct {
	Path     string `json:"path"`
	Library  int    `json:"library"`
	History  int    `json:"history"`
	Manga    int    `json:"manga"`
	Activity int    `json:"activity"`
	Skipped  int    `json:"skipped"`
}

// RestoreCount says how many entries of a list a restore added, replaced with
// the backup's newer copy, and kept because the copy here was as new or newer.
type RestoreCount struct {
	Added   int `json:"added"`
	Updated int `json:"updated"`
	Kept    int `json:"kept"`
}

// RestoreSummary says what a restore changed. CreatedAt is when the backup was
// made (RFC 3339, empty when the file does not say). Ignored counts entries
// this version does not restore. Preferences is "applied", "unchanged" or
// "ignored" (the backup's preferences are not valid here). Settings are the
// settings in force after the restore.
type RestoreSummary struct {
	CreatedAt   string       `json:"createdAt"`
	Library     RestoreCount `json:"library"`
	History     RestoreCount `json:"history"`
	Manga       RestoreCount `json:"manga"`
	Activity    RestoreCount `json:"activity"`
	Ignored     int          `json:"ignored"`
	Preferences string       `json:"preferences"`
	Settings    Settings     `json:"settings"`
}

// UndoSummary says what undoing a restore put back. Kept counts entries left as
// they are because they changed after the restore.
type UndoSummary struct {
	Restored    int      `json:"restored"`
	Kept        int      `json:"kept"`
	Preferences bool     `json:"preferences"`
	Settings    Settings `json:"settings"`
}

// LastRestore says whether the last restore can still be undone, and when it
// ran (RFC 3339).
type LastRestore struct {
	Undoable   bool   `json:"undoable"`
	RestoredAt string `json:"restoredAt"`
}

// ListImport says what importing the AniList or MyAnimeList list did to Minha
// Lista. Added counts the anime that went in and Existing the ones that were
// already there. Adult counts adult titles left out, as search and discovery
// leave them out. Unmatched has the MyAnimeList titles that have no AniList
// entry, which the app cannot open.
type ListImport struct {
	Provider  string   `json:"provider"`
	Added     int      `json:"added"`
	Existing  int      `json:"existing"`
	Adult     int      `json:"adult"`
	Unmatched []string `json:"unmatched"`
}

// ActivityEntry is one line of the activity log: an episode watched to the end
// or to 80% of its duration, or a manga chapter read to its last page. The log
// keeps one entry per episode or chapter per day. Day is the local date it
// happened on (YYYY-MM-DD) and At the Unix time of the first time that day.
// Work is the anime's Key() or the MangaDex manga ID. Seconds is the episode's
// duration, when the player knew it.
type ActivityEntry struct {
	Kind      string  `json:"kind"` // "anime" or "manga"
	Day       string  `json:"day"`
	At        int64   `json:"at"`
	Work      string  `json:"work"`
	Title     string  `json:"title"`
	Cover     string  `json:"cover,omitempty"`
	AniListID int     `json:"anilistId,omitempty"`
	MALID     int     `json:"malId,omitempty"`
	Season    int     `json:"season,omitempty"`
	Episode   float64 `json:"episode,omitempty"`
	Seconds   int     `json:"seconds,omitempty"`
	Chapter   string  `json:"chapter,omitempty"` // MangaDex chapter ID
	Number    string  `json:"number,omitempty"`  // chapter number, as MangaDex gives it
	Language  string  `json:"language,omitempty"`
	Pages     int     `json:"pages,omitempty"`
}

// Key names the entry in the log by its episode (season and number) or its
// chapter, and its day.
func (e ActivityEntry) Key() string {
	if e.Kind == "manga" {
		return "manga|" + e.Work + "|" + e.Chapter + "|" + e.Day
	}
	return "anime|" + e.Work + "|" + strconv.Itoa(e.Season) + "|" + strconv.FormatFloat(e.Episode, 'f', -1, 64) + "|" + e.Day
}
