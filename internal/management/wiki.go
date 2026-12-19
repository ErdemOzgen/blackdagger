package management

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxWikiRevisions = 50
	maxProjectPages  = 200
)

type WikiRevision struct {
	Revision int       `json:"revision"`
	Text     string    `json:"text"`
	At       time.Time `json:"at"`
	Actor    string    `json:"actor,omitempty"`
}

type WikiPage struct {
	ID      string         `json:"id"`
	Project string         `json:"projectId"`
	Folder  string         `json:"folder,omitempty"`
	Title   string         `json:"title"`
	History []WikiRevision `json:"history,omitempty"`
}

func (p *WikiPage) latest() WikiRevision {
	if len(p.History) > 0 {
		return p.History[len(p.History)-1]
	}
	return WikiRevision{}
}

func (w *Workflow) wikiPage() WikiRevision {
	if len(w.Wiki) > 0 {
		return w.Wiki[len(w.Wiki)-1]
	}
	return WikiRevision{}
}

func validPage(text string) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0) && len(text) <= 32768 && strings.TrimSpace(text) != "" && !sensitive.MatchString(text)
}

func validFolder(folder string) bool {
	if folder == "" {
		return true
	}
	if len(folder) > 64 || strings.HasPrefix(folder, "/") || strings.HasSuffix(folder, "/") {
		return false
	}
	parts := strings.Split(folder, "/")
	if len(parts) > 4 {
		return false
	}
	for _, seg := range parts {
		if !identifier.MatchString(seg) || sensitive.MatchString(seg) {
			return false
		}
	}
	return true
}

func validTitle(title string) bool {
	title = strings.TrimSpace(title)
	return title != "" && len(title) <= 80 && utf8.ValidString(title) && !strings.ContainsAny(title, "\x00\r\n") && !sensitive.MatchString(title)
}

func (w *Workflow) savePage(text string, rev int, now time.Time) bool {
	return w.savePageByActor(text, rev, now, "")
}

func (w *Workflow) savePageByActor(text string, rev int, now time.Time, actor string) bool {
	if !validPage(text) || rev != w.wikiPage().Revision {
		return false
	}
	entry := WikiRevision{Revision: rev + 1, Text: text, At: now.UTC()}
	if actor != "" {
		entry.Actor = sanitizeSubject(actor, "operator")
	}
	w.Wiki = append(w.Wiki, entry)
	w.Wiki = w.Wiki[max(0, len(w.Wiki)-maxWikiRevisions):]
	return true
}

func (ws *Workspace) findWikiPage(project, pageID string) *WikiPage {
	for i := range ws.Pages {
		if ws.Pages[i].Project == project && ws.Pages[i].ID == pageID {
			return &ws.Pages[i]
		}
	}
	return nil
}

func (ws *Workspace) listWikiPages(project string) []object {
	rows := []object{}
	for _, p := range ws.Pages {
		if p.Project != project {
			continue
		}
		latest := p.latest()
		row := object{
			"id":       p.ID,
			"folder":   p.Folder,
			"title":    p.Title,
			"revision": latest.Revision,
		}
		if !latest.At.IsZero() {
			row["updatedAt"] = latest.At.UTC().Format(time.RFC3339)
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		fi, _ := rows[i]["folder"].(string)
		fj, _ := rows[j]["folder"].(string)
		if fi != fj {
			return fi < fj
		}
		ti, _ := rows[i]["title"].(string)
		tj, _ := rows[j]["title"].(string)
		return strings.ToLower(ti) < strings.ToLower(tj)
	})
	return rows
}

func (ws *Workspace) saveWikiPage(project, pageID, folder, title, text string, rev int, now time.Time, actor string) (*WikiPage, string) {
	folder = strings.TrimSpace(folder)
	title = strings.TrimSpace(title)
	if !validPage(text) {
		return nil, "InvalidText"
	}
	if !validFolder(folder) {
		return nil, "InvalidFolder"
	}
	if !validTitle(title) {
		return nil, "InvalidTitle"
	}
	entry := WikiRevision{Revision: rev + 1, Text: text, At: now.UTC()}
	if actor != "" {
		entry.Actor = sanitizeSubject(actor, "operator")
	}
	if pageID == "" {
		if rev != 0 {
			return nil, "Conflict"
		}
		count := 0
		for _, p := range ws.Pages {
			if p.Project == project {
				count++
			}
		}
		if count >= maxProjectPages {
			return nil, "Limit"
		}
		created := WikiPage{
			ID:      "P-" + id()[:12],
			Project: project,
			Folder:  folder,
			Title:   title,
			History: []WikiRevision{entry},
		}
		ws.Pages = append(ws.Pages, created)
		return &ws.Pages[len(ws.Pages)-1], ""
	}
	p := ws.findWikiPage(project, pageID)
	if p == nil || p.latest().Revision != rev {
		return nil, "Conflict"
	}
	p.Folder = folder
	p.Title = title
	p.History = append(p.History, entry)
	p.History = p.History[max(0, len(p.History)-maxWikiRevisions):]
	return p, ""
}
