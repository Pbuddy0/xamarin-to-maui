package worker

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/universalforge/backend/internal/decompiler"
	"github.com/universalforge/backend/internal/generator"
	"github.com/universalforge/backend/internal/generator/android"
	"github.com/universalforge/backend/internal/generator/desktop"
	"github.com/universalforge/backend/internal/generator/ios"
	"github.com/universalforge/backend/internal/generator/maui"
	"github.com/universalforge/backend/internal/generator/web"
	"github.com/universalforge/backend/internal/ir"
	"github.com/universalforge/backend/internal/passes"
	"github.com/universalforge/backend/internal/qa"
)

type Platform int

const (
	PlatformWeb Platform = iota
	PlatformAndroid
	PlatformIOS
	PlatformDesktop
)

func platformFromTarget(target string) Platform {
	switch target {
	case "web":
		return PlatformWeb
	case "apk", "android":
		return PlatformAndroid
	case "ipa", "ios":
		return PlatformIOS
	case "desktop":
		return PlatformDesktop
	default:
		return PlatformWeb
	}
}

type PipelineResult struct {
	Files         []generator.GeneratedFile
	QAReport      *qa.QAReport
	QualityScore  float64
	IRData        *ir.IR
	CodeIR        *ir.CodeIR
	OutputDir     string
	GeneratedSize int64
	Duration      time.Duration
	BuildArtifact string
	BuildError    error
	PassWarnings  []string
	ParseWarnings []string
}

type Pipeline interface {
	Source() string
	Targets() []string
	Decompile(ctx context.Context, inputURL string, outputDir string) (*decompiler.Result, error)
	ExtractIR(ctx context.Context, decompiled *decompiler.Result) (*ir.IR, error)
	GenerateCode(ctx context.Context, irData *ir.IR, target string, outputDir string) ([]generator.GeneratedFile, error)
	RunQA(ctx context.Context, irData *ir.IR, target string, outputDir string) *qa.QAReport
	Execute(ctx context.Context, qj QueuedJob, inputURL string, outputDir string) (*PipelineResult, error)
}

// ExecuteBase runs the original template-based pipeline.
func ExecuteBase(
	ctx context.Context, qj QueuedJob, inputURL string, outputDir string,
	decomp decompiler.Decompiler,
	extractIR func(*decompiler.Result) (*ir.IR, error),
	source string,
) (*PipelineResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()

	start := time.Now()
	slog.Info("Pipeline: starting", "source", source, "target", qj.Target, "job_id", qj.ID, "request_id", qj.RequestID)

	decompResult, err := decomp.Decompile(ctx, inputURL, outputDir)
	if err != nil {
		return nil, fmt.Errorf("%s pipeline: decompile: %w", source, err)
	}

	irData, err := extractIR(decompResult)
	if err != nil {
		return nil, fmt.Errorf("%s pipeline: extract IR: %w", source, err)
	}

	if vr := ir.Validate(irData); !vr.Valid {
		return nil, fmt.Errorf("%s pipeline: IR validation: %w", source, vr)
	}

	files, err := generateForTarget(irData, qj.Target, outputDir)
	if err != nil {
		return nil, fmt.Errorf("%s pipeline: generate: %w", source, err)
	}

	generatedCount := len(files)
	emptyCount := 0
	for _, f := range files {
		if len(f.Content) == 0 {
			emptyCount++
			slog.Warn("Pipeline: empty generated file", "source", source, "target", qj.Target, "path", f.Path)
			continue
		}
		fullPath := filepath.Join(outputDir, f.Path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return nil, fmt.Errorf("%s pipeline: mkdir %s: %w", source, filepath.Dir(fullPath), err)
		}
		if err := os.WriteFile(fullPath, []byte(f.Content), 0644); err != nil {
			return nil, fmt.Errorf("%s pipeline: write %s: %w", source, f.Path, err)
		}
	}

	if generatedCount == 0 {
		return nil, fmt.Errorf("%s pipeline: generator produced zero files", source)
	}

	if len(files) == emptyCount {
		return nil, fmt.Errorf("%s pipeline: all %d generated files are empty", source, emptyCount)
	}

	setupFiles := generateSetupFiles(files, qj.Target)
	files = append(files, setupFiles...)

	report := qaForTarget(irData, qj.Target, outputDir)
	score := qa.ComputeQualityScore(report)

	if score < 30 {
		slog.Error("Pipeline: quality score below threshold", "source", source, "target", qj.Target, "score", score)
	}

	var totalSize int64
	for _, f := range files {
		totalSize += int64(len(f.Content))
	}

	slog.Info("Pipeline: complete", "source", source, "target", qj.Target, "files", len(files), "score", score, "duration", time.Since(start))

	return &PipelineResult{
		Files:         files,
		QAReport:      report,
		QualityScore:  score,
		IRData:        irData,
		OutputDir:     outputDir,
		GeneratedSize: totalSize,
		Duration:      time.Since(start),
	}, nil
}

// ExecuteEnhanced runs the full J2ObjC-inspired pipeline:
//  1. Decompile → extract raw binary information
//  2. Build CodeIR → populate types, methods, control flow, call graph
//  3. Semantic Analysis → resolve types, inheritance, entry points
//  4. IR Extraction → extract UI-level IR from manifest/resources
//  5. Post-Generation Passes → API mapping, type bridging, memory model, dead code
//  6. Code Generation → AST-to-AST translation to target platform
//  7. Post-Gen Passes → formatting, import optimization, store compliance
//  8. QA → quality scoring
func ExecuteEnhanced(
	ctx context.Context, qj QueuedJob, inputURL string, outputDir string,
	decomp decompiler.Decompiler,
	extractIR func(*decompiler.Result) (*ir.IR, error),
	source string,
) (*PipelineResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()

	start := time.Now()
	slog.Info("Pipeline: starting (enhanced)", "source", source, "target", qj.Target,
		"job_id", qj.ID, "request_id", qj.RequestID)

	decompResult, err := decomp.Decompile(ctx, inputURL, outputDir)
	if err != nil {
		return nil, fmt.Errorf("%s pipeline: decompile: %w", source, err)
	}

	var codeIR *ir.CodeIR
	if semanticDecomp, ok := decomp.(decompiler.SemanticDecompiler); ok {
		slog.Info("Pipeline: using semantic decompiler", "source", source)
		codeIR, _, err = semanticDecomp.DecompileToIR(ctx, inputURL, outputDir)
		if err != nil {
			slog.Warn("Pipeline: semantic decompile failed, falling back", "err", err)
			codeIR = buildCodeIRFromDecomp(decompResult, source)
		}
	} else {
		slog.Info("Pipeline: basic decompiler, building minimal CodeIR", "source", source)
		codeIR = buildCodeIRFromDecomp(decompResult, source)
	}

	analyzer := ir.NewSemanticAnalyzer(codeIR)
	semResult := analyzer.Analyze()
	if !semResult.Success {
		slog.Warn("Pipeline: semantic analysis had errors",
			"errors", len(semResult.Errors))
	}

	irData, err := extractIR(decompResult)
	if err != nil {
		return nil, fmt.Errorf("%s pipeline: extract IR: %w", source, err)
	}
	codeIR.ManifestIR = irData

	passCtx := &passes.PassContext{
		CodeIR:         codeIR,
		SourcePlatform: source,
		TargetPlatform: mapTarget(qj.Target),
	}
	if err := passes.DefaultCodeIRPasses().Run(passCtx); err != nil {
		slog.Warn("Pipeline: code IR pass failed", "err", err)
	}

	var files []generator.GeneratedFile
	engine := generator.NewEngine(outputDir)
	engine.RegisterGenerator(ios.NewGenerator())
	engine.RegisterGenerator(android.NewGenerator())
	engine.RegisterGenerator(web.NewGenerator())
	engine.RegisterGenerator(desktop.NewGenerator())
	engine.RegisterGenerator(maui.NewMAUIGenerator())

	// Register AST-to-AST generators for enhanced transpilation
	if astIOS := ios.NewASTGenerator(); astIOS != nil {
		engine.RegisterASTGenerator(astIOS)
	}
	if astAndroid := android.NewASTGenerator(); astAndroid != nil {
		engine.RegisterASTGenerator(astAndroid)
	}
	if astWeb := web.NewASTGenerator(); astWeb != nil {
		engine.RegisterASTGenerator(astWeb)
	}
	if astMAUI := maui.NewMAUIGenerator(); astMAUI != nil {
		engine.RegisterASTGenerator(astMAUI)
	}

	target := generator.TargetPlatform(mapTarget(qj.Target))
	if astGen, ok := engine.ASTGenerator(target); ok {
		slog.Info("Pipeline: using AST-to-AST generator", "target", qj.Target)
		files, err = astGen.GenerateFromCodeIR(codeIR, irData)
		if err != nil {
			slog.Warn("Pipeline: AST generation failed, falling back to template", "err", err)
			files, err = generateForTarget(irData, qj.Target, outputDir)
		}
	} else {
		files, err = generateForTarget(irData, qj.Target, outputDir)
	}
	if err != nil {
		return nil, fmt.Errorf("%s pipeline: generate: %w", source, err)
	}

	passCtx.Files = files
	if err := passes.DefaultPostGenPasses().Run(passCtx); err != nil {
		slog.Warn("Pipeline: post-gen pass failed", "err", err)
	}
	files = passCtx.Files

	generatedCount := 0
	emptyCount := 0
	for _, f := range files {
		if len(f.Content) == 0 {
			emptyCount++
			continue
		}
		fullPath := filepath.Join(outputDir, f.Path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return nil, fmt.Errorf("%s pipeline: mkdir %s: %w", source, filepath.Dir(fullPath), err)
		}
		if err := os.WriteFile(fullPath, []byte(f.Content), 0644); err != nil {
			return nil, fmt.Errorf("%s pipeline: write %s: %w", source, f.Path, err)
		}
		generatedCount++
	}

	if generatedCount == 0 {
		return nil, fmt.Errorf("%s pipeline: generator produced zero files", source)
	}

	setupFiles := generateSetupFiles(files, qj.Target)
	files = append(files, setupFiles...)

	report := qaForTarget(irData, qj.Target, outputDir)
	score := qa.ComputeQualityScore(report)

	var totalSize int64
	for _, f := range files {
		totalSize += int64(len(f.Content))
	}

	slog.Info("Pipeline: complete (enhanced)", "source", source, "target", qj.Target,
		"files", len(files), "score", score,
		"types", len(codeIR.TypeIndex),
		"duration", time.Since(start))

	return &PipelineResult{
		Files:         files,
		QAReport:      report,
		QualityScore:  score,
		IRData:        irData,
		CodeIR:        codeIR,
		OutputDir:     outputDir,
		GeneratedSize: totalSize,
		Duration:      time.Since(start),
		PassWarnings:  passCtx.Warnings,
		ParseWarnings: collectParseWarnings(codeIR),
	}, nil
}

func buildCodeIRFromDecomp(result *decompiler.Result, source string) *ir.CodeIR {
	codeIR := ir.NewCodeIR()
	codeIR.Packages = []*ir.Package{
		{Name: "app", Types: []*ir.TypeDecl{}},
	}
	return codeIR
}

// autoDetectDecompiler checks if the input is source code and returns
// the appropriate decompiler. Source code input gives +30-40% quality
// because there's no decompilation loss.
func autoDetectDecompiler(inputURL string, fallback decompiler.Decompiler) decompiler.Decompiler {
	if strings.HasSuffix(inputURL, ".zip") || strings.HasSuffix(inputURL, ".tar.gz") || strings.HasSuffix(inputURL, ".tgz") {
		return fallback
	}
	if strings.HasSuffix(inputURL, ".apk") {
		return fallback
	}
	if strings.HasSuffix(inputURL, ".ipa") {
		return fallback
	}
	if strings.HasSuffix(inputURL, ".html") || strings.HasSuffix(inputURL, ".htm") || strings.HasSuffix(inputURL, ".css") || strings.HasSuffix(inputURL, ".js") {
		return fallback
	}

	// Check if the input path contains source files
	exts := map[string]bool{".java": true, ".kt": true, ".swift": true, ".cs": true, ".xaml": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true}
	if info, err := os.Stat(inputURL); err == nil && info.IsDir() {
		hasSource := false
		filepath.Walk(inputURL, func(path string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() || hasSource {
				return nil
			}
			if exts[filepath.Ext(path)] {
				hasSource = true
			}
			return filepath.SkipDir
		})
		if hasSource {
			slog.Info("Pipeline: source code detected, using SourceDecompiler", "path", inputURL)
			return decompiler.NewSourceDecompiler()
		}
	}

	return fallback
}

func collectParseWarnings(codeIR *ir.CodeIR) []string {
	var warnings []string
	for _, td := range codeIR.TypeIndex {
		for _, w := range td.ParseWarnings {
			warnings = append(warnings, fmt.Sprintf("%s: %s", td.FullName(), w))
		}
		for _, md := range td.Methods {
			for _, w := range md.ParseWarnings {
				warnings = append(warnings, fmt.Sprintf("%s.%s: %s", td.FullName(), md.Name, w))
			}
		}
	}
	return warnings
}

func generateSetupFiles(files []generator.GeneratedFile, target string) []generator.GeneratedFile {
	plat := platformFromTarget(target)
	var setupSH, installMD string
	bq := "`"

	switch plat {
	case PlatformWeb:
		setupSH = "#!/bin/bash\n# Auto-generated setup script by Authonex\necho \"Installing dependencies...\"\nnpm install\necho \"\"\necho \"To start the development server:\"\necho \"  npm run dev\"\necho \"\"\necho \"To build for production:\"\necho \"  npm run build\"\n"
		installMD = "# Generated Project (Web)\n\nThis project was automatically converted by **Authonex**.\n\n## Quick Start\n\n" + bq + bq + bq + "bash\nnpm install\nnpm run dev\n" + bq + bq + bq + "\n\n## Build for Production\n\n" + bq + bq + bq + "bash\nnpm run build\n" + bq + bq + bq + "\n\n## Environment Variables\n\nCreate a " + bq + ".env.local" + bq + " file in the project root with your configuration.\n\n## Project Structure\n\nThe converted output is ready to use with Next.js 14 (App Router)."
	case PlatformAndroid:
		setupSH = "#!/bin/bash\n# Auto-generated setup script by Authonex\nset -e\nGRADLE_VERSION=8.2\nGRADLE_ZIP=\"gradle-${GRADLE_VERSION}-bin.zip\"\nGRADLE_URL=\"https://services.gradle.org/distributions/${GRADLE_ZIP}\"\nif [ ! -d \"gradle-${GRADLE_VERSION}\" ]; then\n  echo \"Downloading Gradle ${GRADLE_VERSION}...\"\n  curl -fsSL \"$GRADLE_URL\" -o \"$GRADLE_ZIP\"\n  unzip -q \"$GRADLE_ZIP\"\n  rm \"$GRADLE_ZIP\"\nfi\n./gradle-${GRADLE_VERSION}/bin/gradle assembleDebug\n echo \"\"\necho \"APK location: app/build/outputs/apk/debug/\"\n"
		installMD = "# Generated Project (Android)\n\nThis project was automatically converted by **Authonex**.\n\n## Prerequisites\n\n- JDK 17 (e.g. Eclipse Temurin 17)\n- Android SDK Build-Tools 34+, Platform 34\n- Set `ANDROID_HOME` to your SDK path\n\n## Quick Start\n\n" + bq + bq + bq + "bash\n./setup.sh\n" + bq + bq + bq + "\n\nOr build manually with your local Gradle:\n\n" + bq + bq + bq + "bash\n./gradlew assembleDebug\n" + bq + bq + bq + "\n\nThe output APK will be at " + bq + "app/build/outputs/apk/debug/app-debug.apk" + bq + "."
	case PlatformIOS:
		setupSH = "#!/bin/bash\n# Auto-generated setup script by Authonex\necho \"Opening Xcode workspace...\"\nxed .\necho \"\"\necho \"To build from command line:\"\necho \"  xcodebuild -scheme App -destination 'platform=iOS Simulator,name=iPhone 15'\"\n"
		installMD = "# Generated Project (iOS)\n\nThis project was automatically converted by **Authonex**.\n\n## Quick Start\n\n" + bq + bq + bq + "bash\nxed .\n" + bq + bq + bq + "\n\nThen press Cmd+R to run in the simulator.\n\n## Build from Command Line\n\n" + bq + bq + bq + "bash\nxcodebuild -scheme App -destination 'platform=iOS Simulator,name=iPhone 15'\n" + bq + bq + bq
	case PlatformDesktop:
		setupSH = "#!/bin/bash\n# Auto-generated setup script by Authonex\necho \"Installing dependencies...\"\nnpm install\necho \"\"\necho \"To start the application:\"\necho \"  npm start\"\necho \"\"\necho \"To build for distribution:\"\necho \"  npm run build\"\n"
		installMD = "# Generated Project (Desktop)\n\nThis project was automatically converted by **Authonex**.\n\n## Quick Start\n\n" + bq + bq + bq + "bash\nnpm install\nnpm start\n" + bq + bq + bq + "\n\n## Build for Distribution\n\n" + bq + bq + bq + "bash\nnpm run build\n" + bq + bq + bq
	}

	_ = files
	return []generator.GeneratedFile{
		{Path: "setup.sh", Content: setupSH},
		{Path: "INSTALL.md", Content: installMD},
	}
}
