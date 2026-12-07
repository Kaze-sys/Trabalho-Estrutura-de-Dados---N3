func servirArquivosWeb(dirWeb string) http.HandlerFunc {
	baseAbs, err := filepath.Abs(dirWeb)
	if err != nil {
		baseAbs = dirWeb
	}
	if baseReal, err := filepath.EvalSymlinks(baseAbs); err == nil {
		baseAbs = baseReal
	}

	return func(w http.ResponseWriter, r *http.Request) {
		caminhoRelativo := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if caminhoRelativo == "" || caminhoRelativo == "." {
			caminhoRelativo = "index.html"
		}

		alvoAbs, err := filepath.Abs(filepath.Join(baseAbs, filepath.FromSlash(caminhoRelativo)))
		if err != nil {
			http.NotFound(w, r)
			return
		}

		alvoReal, err := filepath.EvalSymlinks(alvoAbs)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		relativo, err := filepath.Rel(baseAbs, alvoReal)
		if err != nil ||
			relativo == ".." ||
			strings.HasPrefix(relativo, ".."+string(filepath.Separator)) ||
			filepath.IsAbs(relativo) {
			http.NotFound(w, r)
			return
		}

		arquivo, err := os.Open(alvoReal)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer arquivo.Close()

		info, err := arquivo.Stat()
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}

		leitor := io.NewSectionReader(arquivo, 0, info.Size())
		http.ServeContent(w, r, info.Name(), info.ModTime(), leitor)
	}
}
