package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	port := flag.Int("port", 9001, "port")
	id := flag.String("id", "sg", "node id")
	baseDir := flag.String("dir", "./storage", "storage root")
	flag.Parse()

	nodeDir := filepath.Join(*baseDir, *id)
	os.MkdirAll(nodeDir, 0755)

	// ---------------- REPLICATE FROM CENTRAL ----------------
	http.HandleFunc("/replicate", func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(200 << 20)

		fileID := r.FormValue("id")
		filename := r.FormValue("filename")

		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "file error", 400)
			return
		}
		defer file.Close()

		dst := filepath.Join(nodeDir, fileID+"_"+filename)
		out, err := os.Create(dst)
		if err != nil {
			http.Error(w, "save error", 500)
			return
		}
		defer out.Close()

		io.Copy(out, file)
		w.WriteHeader(http.StatusCreated)
	})

	// ---------------- PREVIEW FILE ----------------
	http.HandleFunc("/file/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/file/")
		matches, _ := filepath.Glob(filepath.Join(nodeDir, id+"_*"))
		if len(matches) == 0 {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, matches[0])
	})

	// ---------------- FORCE DOWNLOAD ----------------
	http.HandleFunc("/download/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/download/")
		matches, _ := filepath.Glob(filepath.Join(nodeDir, id+"_*"))
		if len(matches) == 0 {
			http.NotFound(w, r)
			return
		}

		// THIS LINE FORCES AUTO DOWNLOAD
		w.Header().Set("Content-Disposition", "attachment")
		http.ServeFile(w, r, matches[0])
	})

	// ---------------- DELETE FILE ----------------
	http.HandleFunc("/delete/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/delete/")
		matches, _ := filepath.Glob(filepath.Join(nodeDir, id+"_*"))
		for _, f := range matches {
			os.Remove(f)
		}
		w.Write([]byte("deleted"))
	})

	// ---------------- LIST FILES (FOR GALLERY) ----------------
	http.HandleFunc("/list-files", func(w http.ResponseWriter, r *http.Request) {
		list := []string{}
		items, _ := os.ReadDir(nodeDir)
		for _, it := range items {
			if !it.IsDir() {
				list = append(list, it.Name())
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})

	// ---------------- GALLERY PAGE (/) ----------------
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`
<!DOCTYPE html>
<html>
<head>
<title>Picture Storage</title>
<style>
body { font-family: Arial; background:#f4f6f8; padding:20px; }
h2 { margin-bottom:20px; }
.grid { display:grid; grid-template-columns:repeat(auto-fill,220px); gap:16px; }
.card {
	background:#fff;
	padding:10px;
	border-radius:8px;
	box-shadow:0 2px 6px rgba(0,0,0,0.1);
}
.card img { width:100%; border-radius:4px; }
.name { font-size:12px; word-break:break-all; margin-bottom:6px; }
</style>
</head>
<body>

<h2>Picture Storage</h2>
<div class="grid" id="gallery"></div>

<script>
fetch('/list-files')
.then(r => r.json())
.then(files => {
	const g = document.getElementById('gallery');
	files.forEach(name => {
		const id = name.split('_')[0];
		const div = document.createElement('div');
		div.className = 'card';
		div.innerHTML =
			"<div class='name'>" + name + "</div>" +
			"<img src='/file/" + id + "'>";
		g.appendChild(div);
	});
});
</script>

</body>
</html>
		`))
	})

	log.Printf("STORAGE %s running on :%d (%s)", *id, *port, nodeDir)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), nil))
}
