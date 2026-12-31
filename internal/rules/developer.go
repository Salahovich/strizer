package rules

import (
	"runtime"

	"github.com/Salahovich/strizer/internal/model"
)

func all() []Rule {
	if runtime.GOOS == "windows" {
		return append(windows(), developer()...)
	}
	return append(linux(), developer()...)
}

func developer() []Rule {
	return []Rule{
		{
			id: "npm", title: "npm, pnpm and Yarn caches", group: "Developer tools", verdict: model.Safe, how: model.Delete,
			paths: []string{"{local}/npm-cache/_cacache", "{local}/npm-cache/_npx", "{home}/.npm/_cacache", "{home}/.npm/_npx", "{local}/Yarn/Cache", "{cache}/yarn", "{local}/pnpm-cache", "{local}/pnpm/metadata*", "{home}/.bun/install/cache"},
			what:  "Packages that npm, Yarn or Bun has downloaded.", effect: "The next install downloads what it needs. Your projects keep working.",
		},
		{
			id: "pip", title: "Python caches", group: "Developer tools", verdict: model.Safe, how: model.Delete,
			paths: []string{"{local}/pip/Cache", "{cache}/pip", "{local}/uv/cache", "{cache}/uv", "{local}/pypoetry/Cache", "{home}/.conda/pkgs"},
			what:  "Packages that pip, uv or Poetry has downloaded.", effect: "The next install downloads what it needs. Environments keep working.",
		},
		{
			id: "gobuild", title: "Go build cache", group: "Developer tools", verdict: model.Safe, how: model.Delete, inside: true,
			paths: []string{"{local}/go-build", "{local}/golangci-lint", "{local}/gopls"},
			what:  "Compiled parts of Go programs.", effect: "The next build takes longer, once.",
		},
		{
			id: "tools", title: "Other caches of build tools", group: "Developer tools", verdict: model.Safe, how: model.Delete,
			paths: []string{"{local}/electron/Cache", "{local}/electron-builder/Cache", "{local}/node-gyp/Cache", "{local}/NuGet/v3-cache", "{local}/NuGet/http-cache", "{local}/Cypress/Cache", "{local}/deno/npm", "{local}/deno/deps", "{local}/deno/gen", "{local}/Composer/files", "{local}/Composer/repo", "{local}/ccache", "{cache}/sccache", "{local}/Mozilla/sccache", "{home}/.gradle/.tmp", "{home}/.gradle/daemon"},
			what:  "What Electron, NuGet, Cypress and others have downloaded.", effect: "They download it again when they need it.",
		},
		{
			id: "jetbrains", title: "Caches of JetBrains editors", group: "Developer tools", verdict: model.Safe, how: model.Delete,
			apps:  []string{"idea64.exe", "goland64.exe", "pycharm64.exe", "webstorm64.exe", "rider64.exe", "clion64.exe", "phpstorm64.exe"},
			paths: []string{"{local}/JetBrains/*/caches", "{local}/JetBrains/*/index", "{local}/JetBrains/*/compile-server"},
			what:  "The index that makes search in your projects fast.", effect: "The editor indexes a project again when you open it. Settings and local history stay.",
		},
		{
			id: "libraries", title: "Libraries for Go, Java, .NET and Rust", group: "Developer tools", verdict: model.Look, how: model.Delete,
			paths: []string{"{home}/go/pkg/mod", "{home}/.m2/repository", "{home}/.gradle/caches", "{home}/.gradle/wrapper/dists", "{home}/.nuget/packages", "{home}/.cargo/registry", "{home}/.cargo/git"},
			what:  "Libraries that all your projects share.", effect: "The next build downloads them again, which needs time and internet. A library that you have only installed on this computer would be lost.",
		},
		{
			id: "playwright", title: "Browsers for tests", group: "Developer tools", verdict: model.Look, how: model.Delete,
			paths: []string{"{local}/ms-playwright/*", "{local}/puppeteer/*", "{home}/.cache/puppeteer/*", "{home}/.cache/ms-playwright/*"},
			what:  "Browsers that Playwright and Puppeteer have downloaded. Old versions stay after an update.", effect: "“npx playwright install” downloads the one that a project needs.",
		},
		{
			id: "modules", title: "Packages of projects you left alone", group: "Projects", verdict: model.Look, how: model.Delete, least: 20 << 20,
			find: inProjects(
				project{folder: "node_modules", beside: []string{"package.json"}},
				project{folder: ".venv", in: "pyvenv.cfg"}, project{folder: "venv", in: "pyvenv.cfg"},
			),
			what: "The packages in projects that you have not changed for a while. Your own code is not in there.", effect: "Before you work on such a project again, install its packages: “npm install”, for example.",
		},
		{
			id: "builds", title: "Builds of projects you left alone", group: "Projects", verdict: model.Look, how: model.Delete, least: 20 << 20,
			find: inProjects(
				project{folder: "target", beside: []string{"Cargo.toml", "pom.xml"}},
				project{folder: "obj", beside: []string{"*.csproj", "*.vbproj", "*.fsproj"}},
				project{folder: ".next", beside: []string{"package.json"}},
				project{folder: ".nuxt", beside: []string{"package.json"}},
				project{folder: ".turbo", beside: []string{"package.json"}},
				project{folder: ".gradle", beside: []string{"build.gradle*", "settings.gradle*"}},
				project{folder: ".dart_tool", beside: []string{"pubspec.yaml"}},
			),
			what: "What build tools have made in projects that you have not changed for a while.", effect: "The next build makes it again.",
		},
		{
			id: "emulators", title: "Android emulators", group: "Developer tools", verdict: model.Look, how: model.Advice, least: 200 << 20,
			paths: []string{"{home}/.android/avd/*.avd", "{local}/Android/Sdk/system-images/*"},
			what:  "Whole phones with their apps and data, and the Android versions for them.", effect: "Delete the ones you do not need in Android Studio, under Device Manager and SDK Manager.",
		},
		{
			id: "ollama", title: "Models of Ollama", group: "AI models", verdict: model.Look, how: model.Advice, least: 200 << 20,
			paths: []string{"{home}/.ollama/models"}, command: "ollama list",
			what: "Language models that run on this computer.", effect: "“ollama rm” with a name from the list removes one. You can download it again.",
		},
		{
			id: "models", title: "Other AI models", group: "AI models", verdict: model.Look, how: model.Delete, least: 200 << 20,
			paths: []string{"{home}/.lmstudio/models/*/*", "{home}/.cache/lm-studio/models/*/*", "{home}/.cache/huggingface/hub/*", "{home}/.cache/whisper/*", "{home}/.cache/torch/hub/checkpoints/*"},
			what:  "Models that LM Studio, Hugging Face or Whisper has downloaded.", effect: "An app that uses one downloads it again, which can take a while.",
		},
	}
}
