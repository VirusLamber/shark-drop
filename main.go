package main

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

const htmlPage = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>Shark-Drop // RezzOS Bridge</title>
<style>
  body { font-family: monospace; background: #0d1117; color: #c9d1d9; max-width: 700px; margin: 40px auto; padding: 0 20px; }
  h1 { color: #58a6ff; }
  .box { border: 1px solid #30363d; padding: 20px; border-radius: 6px; margin-bottom: 20px; background: #161b22; }
  a { color: #58a6ff; text-decoration: none; }
  a:hover { text-decoration: underline; }
  input[type=submit] { background: #238636; color: white; border: none; padding: 8px 16px; border-radius: 4px; cursor: pointer; font-family: monospace; }
  ul { list-style: none; padding: 0; }
  li { padding: 6px 0; border-bottom: 1px solid #21262d; }
</style>
</head>
<body>
  <h1>🦈 Shark-Drop Bridge</h1>
  <div class="box">
    <h3>Upload File to VM</h3>
    <form enctype="multipart/form-data" action="/upload" method="post">
      <input type="file" name="file" required />
      <input type="submit" value="Upload" />
    </form>
  </div>
  <div class="box">
    <h3>Files in Current Directory</h3>
    <ul>
      {{range .}}
        <li>📄 <a href="/files/{{.}}">{{.}}</a></li>
      {{else}}
        <li>Directory is empty</li>
      {{end}}
    </ul>
  </div>
</body>
</html>`

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	switch os.Args[1] {
	case "serve":
		port := "8080"
		if len(os.Args) > 2 {
			port = os.Args[2]
		}
		runServer(port)
	case "init":
		if len(os.Args) < 3 {
			fmt.Println("Please specify a stack: c, py, or go")
			return
		}
		initEnv(os.Args[2])
	default:
		printHelp()
	}
}

func printHelp() {
	fmt.Println("🦈 Shark-Drop — instant file bridge & dev bootstrapper for RezzOS-Workbench")
	fmt.Println("\nUsage:")
	fmt.Println("  shark-drop serve [port]   Start local web file bridge (default: 8080)")
	fmt.Println("  shark-drop init <stack>   Install packages and generate starter file (c | py | go)")
}

func runServer(port string) {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		entries, _ := os.ReadDir(".")
		var files []string
		for _, e := range entries {
			if !e.IsDir() {
				files = append(files, e.Name())
			}
		}
		tmpl := template.Must(template.New("index").Parse(htmlPage))
		tmpl.Execute(w, files)
	})

	http.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()

		dst, err := os.Create(filepath.Base(header.Filename))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer dst.Close()
		io.Copy(dst, file)

		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.Handle("/files/", http.StripPrefix("/files/", http.FileServer(http.Dir("."))))

	fmt.Printf("🦈 Shark-Drop listening on http://0.0.0:%s\n", port)
	fmt.Println("Press Ctrl+C to stop")
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Println("Server error:", err)
	}
}

func initEnv(stack string) {
	var pkg, filename, code string

	switch stack {
	case "c":
		pkg = "build-base"
		filename = "main.c"
		code = "#include <stdio.h>\n\nint main() {\n    printf(\"Hello from RezzOS!\\n\");\n    return 0;\n}\n"
	case "py":
		pkg = "python3"
		filename = "main.py"
		code = "print('Hello from RezzOS!')\n"
	case "go":
		pkg = "go"
		filename = "main.go"
		code = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello from RezzOS!\")\n}\n"
	default:
		fmt.Println("Unknown stack. Available options: c, py, go")
		return
	}

	fmt.Printf("📦 Installing %s via apk...\n", pkg)
	cmd := exec.Command("apk", "add", "--no-cache", pkg)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run()

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		os.WriteFile(filename, []byte(code), 0644)
		fmt.Printf("✅ Created starter file: %s\n", filename)
	}
}
