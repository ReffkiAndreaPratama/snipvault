package main

import (
	"flag"
	"fmt"
	"io"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"

	gosta "github.com/ReffkiAndreaPratama/Gosta"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	store := NewStore(storePath())

	var err error
	switch cmd {
	case "add":
		err = cmdAdd(store, args)
	case "list", "ls":
		err = cmdList(store, args)
	case "show", "get":
		err = cmdShow(store, args)
	case "search", "s":
		err = cmdSearch(store, args)
	case "delete", "rm":
		err = cmdDelete(store, args)
	case "tags":
		err = cmdTags(store)
	case "export":
		err = cmdExport(store, args)
	case "import":
		err = cmdImport(store, args)
	case "edit":
		err = cmdEdit(store, args)
	case "sync":
		err = cmdSync(store, args)
	case "serve":
		err = cmdServe(store, args)
	case "version", "--version":
		fmt.Println("snipvault 0.1.0")
	case "help", "--help", "-h":
		usage()
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		usage()
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func storePath() string {
	if p := os.Getenv("SNIPVAULT_FILE"); p != "" {
		return p
	}
	return defaultPath()
}

func usage() {
	fmt.Println(`SnipVault — snippet manager (CLI + web)

USAGE: snipvault <command> [args]

  add <title> [--lang X] [--tags a,b] [--file F | --content C | stdin]
  list | ls
  show <id> | get <id>
  search <query> [--lang X] [--tag X] | s <query>
  delete <id> | rm <id>
  edit <id> [--title T] [--lang X] [--tags a,b] [--content C]
  tags
  sync [--remote URL]      git init + add + commit + push
  serve [--port N]         web UI (Gosta)
  version | help

Env: SNIPVAULT_HOME, SNIPVAULT_FILE`)
}

func cmdAdd(store *Store, args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	lang := fs.String("lang", "", "language")
	tags := fs.String("tags", "", "comma tags")
	file := fs.String("file", "", "read content from file")
	content := fs.String("content", "", "content string")
	if len(args) < 1 {
		return fmt.Errorf("missing title")
	}
	title := args[0]
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	body := *content
	if *file != "" {
		b, err := os.ReadFile(*file)
		if err != nil {
			return err
		}
		body = string(b)
	} else if body == "" && *content == "" {
		// read stdin if not a TTY
		if !isTTY(os.Stdin) {
			b, _ := io.ReadAll(os.Stdin)
			body = string(b)
		}
	}
	sn, err := store.Add(Snippet{Title: title, Content: strings.TrimRight(body, "\n"), Language: *lang, Tags: parseTags(*tags)})
	if err != nil {
		return err
	}
	fmt.Println("added", sn.ID)
	return nil
}

func cmdList(store *Store, _ []string) error {
	for _, sn := range store.List() {
		fmt.Printf("%-12s %-8s %-30s %s\n", sn.ID, sn.Language, sn.Title, strings.Join(sn.Tags, ","))
	}
	return nil
}

func cmdShow(store *Store, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing id")
	}
	sn, ok := store.Get(args[0])
	if !ok {
		return fmt.Errorf("not found: %s", args[0])
	}
	fmt.Printf("# %s (%s)\n", sn.Title, sn.ID)
	if sn.Language != "" {
		fmt.Println("lang:", sn.Language)
	}
	if len(sn.Tags) > 0 {
		fmt.Println("tags:", strings.Join(sn.Tags, ", "))
	}
	fmt.Println()
	fmt.Println(sn.Content)
	return nil
}

func cmdSearch(store *Store, args []string) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	lang := fs.String("lang", "", "language")
	tag := fs.String("tag", "", "tag")
	var q string
	if len(args) >= 1 {
		q = args[0]
	}
	rest := args
	if len(args) >= 1 {
		rest = args[1:]
	}
	if err := fs.Parse(rest); err != nil {
		return err
	}
	for _, sn := range store.Search(q, *lang, *tag) {
		fmt.Printf("%-12s %-8s %-30s %s\n", sn.ID, sn.Language, sn.Title, strings.Join(sn.Tags, ","))
	}
	return nil
}

func cmdDelete(store *Store, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing id")
	}
	if err := store.Delete(args[0]); err != nil {
		return err
	}
	fmt.Println("deleted", args[0])
	return nil
}

func cmdTags(store *Store) error {
	for _, t := range store.Tags() {
		fmt.Println(t)
	}
	return nil
}

func cmdEdit(store *Store, args []string) error {
	fs := flag.NewFlagSet("edit", flag.ContinueOnError)
	title := fs.String("title", "", "title")
	lang := fs.String("lang", "", "language")
	tags := fs.String("tags", "", "tags")
	content := fs.String("content", "", "content")
	if len(args) < 1 {
		return fmt.Errorf("missing id")
	}
	id := args[0]
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	sn, err := store.Update(id, func(s *Snippet) {
		if *title != "" {
			s.Title = *title
		}
		if *lang != "" {
			s.Language = *lang
		}
		if *tags != "" {
			s.Tags = parseTags(*tags)
		}
		if *content != "" {
			s.Content = *content
		}
	})
	if err != nil {
		return err
	}
	fmt.Println("updated", sn.ID)
	return nil
}

func cmdSync(store *Store, args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	remote := fs.String("remote", "", "git remote url")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir := dirOf(storePath())
	run := func(name string, args ...string) error {
		c := exec.Command(name, args...)
		c.Dir = dir
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		return c.Run()
	}
	if _, err := os.Stat(dir + "/.git"); os.IsNotExist(err) {
		if err := run("git", "init"); err != nil {
			return err
		}
	}
	if *remote != "" {
		_ = run("git", "remote", "remove", "origin")
		if err := run("git", "remote", "add", "origin", *remote); err != nil {
			return err
		}
	}
	if err := run("git", "add", "-A"); err != nil {
		return err
	}
	_ = run("git", "-c", "user.name=SnipVault", "-c", "user.email=snipvault@localhost", "commit", "-m", "sync snippets")
	if *remote != "" {
		if err := run("git", "push", "origin", "HEAD"); err != nil {
			return err
		}
	}
	fmt.Println("synced", dir)
	return nil
}

func cmdServe(store *Store, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	port := fs.Int("port", 8080, "port")
	if err := fs.Parse(args); err != nil {
		return err
	}
	app := gosta.NewApp()
	app.Routes(func(r *gosta.Router) {
		r.Get("/", func(w http.ResponseWriter, req *http.Request) {
			var sb strings.Builder
			sb.WriteString("<h1>SnipVault</h1><ul>")
			for _, sn := range store.List() {
				sb.WriteString("<li><b>" + gosta.EscapeHTML(sn.Title) + "</b> <code>" + gosta.EscapeHTML(sn.ID) + "</code></li>")
			}
			sb.WriteString("</ul>")
			gosta.HTML(w, 200, sb.String())
		})
		r.Get("/api/snippets", func(w http.ResponseWriter, req *http.Request) { gosta.JSON(w, 200, store.List()) })
		r.Get("/api/snippets/{id}", func(w http.ResponseWriter, req *http.Request) {
			if sn, ok := store.Get(gosta.Param(req, "id")); ok {
				gosta.JSON(w, 200, sn)
			} else {
				gosta.JSON(w, 404, map[string]string{"error": "not found"})
			}
		})
		r.Get("/api/search", func(w http.ResponseWriter, req *http.Request) {
			gosta.JSON(w, 200, store.Search(gosta.Input(req, "q"), gosta.Input(req, "lang"), gosta.Input(req, "tag")))
		})
		// mutating API
		r.Post("/api/snippets", func(w http.ResponseWriter, req *http.Request) {
			var sn Snippet
			if err := gosta.JSONBody(req, &sn); err != nil {
				gosta.JSON(w, 400, map[string]string{"error": "invalid json"})
				return
			}
			if strings.TrimSpace(sn.Title) == "" {
				gosta.JSON(w, 422, map[string]string{"error": "title required"})
				return
			}
			created, err := store.Add(sn)
			if err != nil {
				gosta.JSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			gosta.JSON(w, 201, created)
		})
		r.Put("/api/snippets/{id}", func(w http.ResponseWriter, req *http.Request) {
			id := gosta.Param(req, "id")
			var in Snippet
			_ = gosta.JSONBody(req, &in)
			updated, err := store.Update(id, func(s *Snippet) {
				if in.Title != "" { s.Title = in.Title }
				if in.Content != "" { s.Content = in.Content }
				if in.Language != "" { s.Language = in.Language }
				if in.Tags != nil { s.Tags = in.Tags }
			})
			if err != nil {
				gosta.JSON(w, 404, map[string]string{"error": err.Error()})
				return
			}
			gosta.JSON(w, 200, updated)
		})
		// web edit form
		r.Get("/edit/{id}", func(w http.ResponseWriter, req *http.Request) {
			id := gosta.Param(req, "id")
			sn, ok := store.Get(id)
			if !ok { gosta.HTML(w, 404, "not found"); return }
			var sb strings.Builder
			sb.WriteString("<form method=\"POST\" action=\"/edit/" + gosta.EscapeHTML(id) + "\">")
			sb.WriteString("<input name=\"title\" value=\"" + gosta.EscapeHTML(sn.Title) + "\"><br>")
			sb.WriteString("<input name=\"lang\" value=\"" + gosta.EscapeHTML(sn.Language) + "\"><br>")
			sb.WriteString("<input name=\"tags\" value=\"" + gosta.EscapeHTML(strings.Join(sn.Tags, ",")) + "\"><br>")
			sb.WriteString("<textarea name=\"content\" rows=\"10\" cols=\"60\">" + gosta.EscapeHTML(sn.Content) + "</textarea><br>")
			sb.WriteString("<button>save</button></form>")
			gosta.HTML(w, 200, sb.String())
		})
		r.Post("/edit/{id}", func(w http.ResponseWriter, req *http.Request) {
			id := gosta.Param(req, "id")
			_, err := store.Update(id, func(s *Snippet) {
				if t := gosta.Input(req, "title"); t != "" { s.Title = t }
				s.Language = gosta.Input(req, "lang")
				s.Tags = parseTags(gosta.Input(req, "tags"))
				s.Content = gosta.Input(req, "content")
			})
			if err != nil { gosta.HTML(w, 404, "not found"); return }
			gosta.Redirect(w, "/edit/"+id)
		})
		r.Delete("/api/snippets/{id}", func(w http.ResponseWriter, req *http.Request) {
			id := gosta.Param(req, "id")
			if err := store.Delete(id); err != nil {
				gosta.JSON(w, 404, map[string]string{"error": err.Error()})
				return
			}
			gosta.JSON(w, 200, map[string]string{"deleted": id})
		})
	})
	app.UseMiddleware(gosta.Recover())
	app.UseMiddleware(gosta.LogRequests())
	fmt.Println("SnipVault web on", "http://127.0.0.1:"+itoa(*port))
	return app.Run("127.0.0.1:" + itoa(*port))
}

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func dirOf(p string) string {
	if i := strings.LastIndex(p, string(os.PathSeparator)); i >= 0 {
		return p[:i]
	}
	return "."
}

func itoa(n int) string { return fmt.Sprintf("%d", n) }


func cmdExport(store *Store, args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	format := fs.String("format", "json", "json|md")
	if err := fs.Parse(args); err != nil { return err }
	snips := store.List()
	if *format == "md" {
		var sb strings.Builder
		for _, sn := range snips {
			sb.WriteString("# " + sn.Title + "\n\n")
			if sn.Language != "" { sb.WriteString("```" + sn.Language + "\n") } else { sb.WriteString("```\n") }
			sb.WriteString(sn.Content + "\n```\n\n")
			if len(sn.Tags) > 0 { sb.WriteString("tags: " + strings.Join(sn.Tags, ", ") + "\n\n") }
		}
		fmt.Print(sb.String())
		return nil
	}
	// json
	out, _ := json.MarshalIndent(snips, "", "  ")
	fmt.Println(string(out))
	return nil
}

func cmdImport(store *Store, args []string) error {
	if len(args) < 1 { return fmt.Errorf("missing file") }
	b, err := os.ReadFile(args[0])
	if err != nil { return err }
	var snips []Snippet
	if err := json.Unmarshal(b, &snips); err != nil { return err }
	if err := store.Import(snips); err != nil { return err }
	fmt.Println("imported", len(snips))
	return nil
}
