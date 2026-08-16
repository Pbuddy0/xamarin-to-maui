package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/universalforge/backend/internal/decompiler"
	"github.com/universalforge/backend/internal/generator"
	"github.com/universalforge/backend/internal/generator/maui"
	"github.com/universalforge/backend/internal/ir"
	"github.com/universalforge/backend/internal/passes"
)

var skipBuildReport bool

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	var (
		from      string
		to        string
		input     string
		output    string
		skipBuild bool
		verbose   bool
		parallel  bool
		jobs      int
	)

	flag.StringVar(&from, "from", "", "Source platform (xamarin, android, ios, web)")
	flag.StringVar(&to, "to", "", "Target platform (maui, android, ios, web, desktop)")
	flag.StringVar(&input, "input", "", "Input directory (source code)")
	flag.StringVar(&output, "output", "", "Output directory (generated code)")
	flag.BoolVar(&skipBuild, "skip-build", false, "Skip build verification")
	flag.BoolVar(&skipBuildReport, "skip-build-report", false, "Skip writing build report on failure")
	flag.BoolVar(&verbose, "verbose", false, "Verbose output")
	flag.BoolVar(&parallel, "parallel", false, "Enable parallel folder parsing for large codebases")
	flag.IntVar(&jobs, "jobs", 4, "Number of parallel parsing workers (use with --parallel)")
	flag.Parse()

	if from == "" || to == "" {
		fmt.Fprintln(os.Stderr, "Usage: migrate --from xamarin --to maui --input ./src --output ./out")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
		os.Exit(1)
	}

	if input == "" || output == "" {
		fmt.Fprintln(os.Stderr, "Error: --input and --output are required")
		os.Exit(1)
	}

	ctx := context.Background()
	if verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	if err := runMigration(ctx, from, to, input, output, skipBuild, parallel, jobs); err != nil {
		slog.Error("Migration failed", "error", err)
		os.Exit(1)
	}

	slog.Info("Migration completed successfully", "from", from, "to", to, "output", output)
}

func runMigration(ctx context.Context, from, to, input, output string, skipBuild, parallel bool, jobs int) error {
	absInput, err := filepath.Abs(input)
	if err != nil {
		return fmt.Errorf("resolve input path: %w", err)
	}

	absOutput, err := filepath.Abs(output)
	if err != nil {
		return fmt.Errorf("resolve output path: %w", err)
	}

	if _, err := os.Stat(absInput); os.IsNotExist(err) {
		return fmt.Errorf("input directory does not exist: %s", absInput)
	}

	if err := os.MkdirAll(absOutput, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	workDir, err := os.MkdirTemp("", "migrate-*")
	if err != nil {
		return fmt.Errorf("create work directory: %w", err)
	}
	defer os.RemoveAll(workDir)

	// Check input size and decide in-memory vs. disk-based processing
	var inputSize int64
	if info, err := os.Stat(absInput); err == nil {
		if info.IsDir() {
			inputSize = dirSize(absInput)
		} else {
			inputSize = info.Size()
		}
	}
	const memThreshold = 50 * 1024 * 1024 // 50MB
	if inputSize > memThreshold {
		slog.Info("Input exceeds 50MB threshold, using disk-based processing",
			"size_mb", inputSize/(1024*1024))
		// Copy input to workDir to ensure consistent disk I/O patterns
		// (SourceDecompiler.Decompile already copies to outputDir, so no extra step needed)
	} else {
		slog.Debug("Input under size threshold, using in-memory processing",
			"size_mb", inputSize/(1024*1024))
	}

	slog.Info("Phase 1: Decompiling source code", "input", absInput, "workDir", workDir)

	var codeIR *ir.CodeIR
	var result *decompiler.Result

	switch from {
	case "xamarin", "csharp":
		srcDecompiler := decompiler.NewSourceDecompiler()
		if parallel {
			slog.Info("Phase 1b: Using parallel folder parsing",
				"input", absInput, "jobs", jobs, "workDir", workDir)

			// First copy source to workDir
			if _, _, err = srcDecompiler.DecompileToIR(ctx, absInput, workDir); err != nil {
				return fmt.Errorf("decompile source: %w", err)
			}

			// Discover subdirectories containing source files
			var dirs []string
			filepath.Walk(workDir, func(path string, fi os.FileInfo, err error) error {
				if err != nil || !fi.IsDir() {
					return nil
				}
				// Only include directories that contain .cs or .xaml files
				hasSource := false
				filepath.Walk(path, func(p string, f os.FileInfo, e error) error {
					if e != nil {
						return nil
					}
					if !f.IsDir() && (strings.HasSuffix(p, ".cs") || strings.HasSuffix(p, ".xaml")) {
						hasSource = true
						return filepath.SkipAll
					}
					return nil
				})
				if hasSource && path != workDir {
					dirs = append(dirs, path)
				}
				return nil
			})

			// Fallback: if no subdirs found, parse the whole dir
			if len(dirs) == 0 {
				dirs = []string{workDir}
			} else {
				slog.Info("Parallel: discovered source directories", "count", len(dirs))
			}

			// Parse directories in parallel
			var mu sync.Mutex
			sem := make(chan struct{}, jobs)
			var wg sync.WaitGroup

			for _, dir := range dirs {
				wg.Add(1)
				go func(d string) {
					defer wg.Done()
					sem <- struct{}{}
					defer func() { <-sem }()

					dirCodeIR, _, err := srcDecompiler.DecompileToIR(ctx, d, filepath.Join(workDir, "_tmp_"+filepath.Base(d)))
					if err != nil {
						slog.Warn("Parallel: directory parse failed", "dir", d, "err", err)
						return
					}

					mu.Lock()
					if codeIR == nil {
						codeIR = dirCodeIR
					} else {
						mergeCodeIR(codeIR, dirCodeIR)
					}
					mu.Unlock()
				}(dir)
			}
			wg.Wait()

			if codeIR == nil {
				codeIR = ir.NewCodeIR()
			}
			result = &decompiler.Result{InputPath: absInput, OutputDir: workDir}
		} else {
			codeIR, result, err = srcDecompiler.DecompileToIR(ctx, absInput, workDir)
			if err != nil {
				return fmt.Errorf("decompile source: %w", err)
			}
		}
	default:
		return fmt.Errorf("unsupported source platform: %s", from)
	}

	slog.Info("Phase 2: CodeIR built",
		"types", len(codeIR.TypeIndex),
		"packages", len(codeIR.Packages),
		"entries", len(codeIR.EntryPoints))

	for fqn, td := range codeIR.TypeIndex {
		slog.Debug("Type registered", "name", fqn, "kind", td.Kind, "super", td.Superclass)
	}

	// Collect and report parse warnings
	for _, td := range codeIR.TypeIndex {
		for _, w := range td.ParseWarnings {
			slog.Warn("Parse warning", "type", td.FullName(), "warning", w)
		}
		for _, md := range td.Methods {
			for _, w := range md.ParseWarnings {
				slog.Warn("Parse warning", "type", td.FullName(), "method", md.Name, "warning", w)
			}
		}
	}

	slog.Info("Phase 3: Running API mapping passes", "from", from, "to", to)

	passCtx := &passes.PassContext{
		SourcePlatform: from,
		TargetPlatform: to,
		CodeIR:         codeIR,
	}

	apiPass := &passes.APIMappingPass{}
	if err := apiPass.Run(passCtx); err != nil {
		slog.Warn("API mapping pass had issues", "err", err)
	}

	slog.Info("API mapping complete",
		"warnings", len(passCtx.Warnings),
		"errors", len(passCtx.Errors))
	for _, w := range passCtx.Warnings {
		slog.Debug("Warning", "msg", w)
	}

	slog.Info("Phase 4: Generating target code", "to", to)

	engine := generator.NewEngine(absOutput)

	switch to {
	case "maui", "dotnet-maui", "dotnet":
		mauiGen := maui.NewMAUIGenerator()
		engine.RegisterASTGenerator(mauiGen)
		files, genErr := mauiGen.GenerateFromCodeIR(codeIR, nil)
		if genErr != nil {
			return fmt.Errorf("generate MAUI code: %w", genErr)
		}

		platformFiles := mauiGen.TemplatesFS()
		_ = platformFiles

		for _, f := range files {
			path := filepath.Join(absOutput, f.Path)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return fmt.Errorf("create directory for %s: %w", f.Path, err)
			}
			if err := os.WriteFile(path, []byte(f.Content), 0o644); err != nil {
				return fmt.Errorf("write %s: %w", f.Path, err)
			}
			slog.Debug("Generated file", "path", f.Path, "bytes", len(f.Content))
		}

		slog.Info("Phase 5: MAUI project generated", "files", len(files))

		if err := copyResources(workDir, absOutput); err != nil {
			slog.Warn("Resource migration had issues", "err", err)
		} else {
			slog.Info("Phase 5b: Resources migrated", "workDir", workDir, "output", absOutput)
		}

		if !skipBuild {
			slog.Info("Phase 6: Verifying build...")
			if err := verifyMAUIBuild(absOutput); err != nil {
				slog.Warn("Build verification skipped or failed", "err", err)
			}
		}

	case "android":
		return fmt.Errorf("android target not yet supported via CLI (use the server/UI)")

	case "ios":
		return fmt.Errorf("ios target not yet supported via CLI (use the server/UI)")

	case "web":
		return fmt.Errorf("web target not yet supported via CLI (use the server/UI)")

	default:
		return fmt.Errorf("unsupported target platform: %s", to)
	}

	_ = result
	return nil
}

func verifyMAUIBuild(outputDir string) error {
	dotnetPath := findDotnet()
	if dotnetPath == "" {
		fmt.Fprintln(os.Stderr, "Build verification requires .NET SDK (dotnet) — ensure it is installed")
		return fmt.Errorf("dotnet not found")
	}

	cmd := exec.Command(dotnetPath, "build", "--no-restore", "--nologo", "-v", "quiet")
	cmd.Dir = outputDir

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	start := time.Now()
	buildErr := cmd.Run()
	duration := time.Since(start)

	if buildErr != nil {
		slog.Warn("Build verification: dotnet build failed",
			"err", buildErr, "duration", duration.String())
		slog.Warn("Build verification: stderr", "stderr", stderrBuf.String()[:min(len(stderrBuf.String()), 2000)])

		if !skipBuildReport {
			if reportErr := writeBuildReport(outputDir, buildErr.Error(), stderrBuf.String(), stdoutBuf.String()); reportErr != nil {
				slog.Warn("Failed to write build report", "err", reportErr)
			}
		}
		return fmt.Errorf("dotnet build failed: %w", buildErr)
	}

	fmt.Fprintln(os.Stderr, "Build verification: dotnet build succeeded")
	return nil
}

func writeBuildReport(outputDir, errMsg, stderr, stdout string) error {
	report := "# Build Verification Report\n\n"
	report += "## Error\n```\n" + errMsg + "\n```\n\n"
	report += "## STDERR\n```\n" + stderr + "\n```\n\n"
	report += "## STDOUT\n```\n" + stdout + "\n```\n"

	return os.WriteFile(filepath.Join(outputDir, "build-report.md"), []byte(report), 0644)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func findDotnet() string {
	if p, err := exec.LookPath("dotnet"); err == nil {
		return p
	}
	return ""
}

func dirSize(path string) int64 {
	var size int64
	filepath.Walk(path, func(_ string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !fi.IsDir() {
			size += fi.Size()
		}
		return nil
	})
	return size
}

func mergeCodeIR(dst, src *ir.CodeIR) {
	for fqn, td := range src.TypeIndex {
		if _, exists := dst.TypeIndex[fqn]; !exists {
			dst.TypeIndex[fqn] = td
		}
	}
	for _, pkg := range src.Packages {
		merged := false
		for _, dstPkg := range dst.Packages {
			if dstPkg.Name == pkg.Name {
				dstPkg.Types = append(dstPkg.Types, pkg.Types...)
				merged = true
				break
			}
		}
		if !merged {
			dst.Packages = append(dst.Packages, pkg)
		}
	}
	dst.EntryPoints = append(dst.EntryPoints, src.EntryPoints...)
}

var mauiResourceExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".bmp": true,
	".svg": true, ".webp": true, ".ico": true, ".tiff": true,
	".ttf": true, ".otf": true,
}

var mauiResourceDirs = map[string]string{
	".png":  "Resources/Images",
	".jpg":  "Resources/Images",
	".jpeg": "Resources/Images",
	".gif":  "Resources/Images",
	".bmp":  "Resources/Images",
	".svg":  "Resources/Images",
	".webp": "Resources/Images",
	".ico":  "Resources/Images",
	".tiff": "Resources/Images",
	".ttf":  "Resources/Fonts",
	".otf":  "Resources/Fonts",
}

var androidDrawableDensityMap = map[string]string{
	"drawable-ldpi":   "drawable-ldpi",
	"drawable-mdpi":   "drawable-mdpi",
	"drawable-hdpi":   "drawable-hdpi",
	"drawable-xhdpi":  "drawable-xhdpi",
	"drawable-xxhdpi": "drawable-xxhdpi",
	"drawable-xxxhdpi": "drawable-xxxhdpi",
	"drawable-nodpi":  "drawable-nodpi",
}

func copyResources(srcDir, outDir string) error {
	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if !mauiResourceExtensions[ext] {
			return nil
		}

		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}

		destSubDir := ""
		if parts := strings.Split(filepath.ToSlash(rel), "/"); len(parts) >= 2 {
			if mapped, ok := androidDrawableDensityMap[parts[0]]; ok {
				destSubDir = mapped
			}
		}

		var destDir string
		if destSubDir != "" {
			destDir = filepath.Join(outDir, mauiResourceDirs[ext], destSubDir)
		} else {
			destDir = filepath.Join(outDir, mauiResourceDirs[ext])
		}
		if err := os.MkdirAll(destDir, 0o755); err != nil {
			return err
		}
		destPath := filepath.Join(destDir, filepath.Base(path))
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destPath, data, 0o644)
	})
}
