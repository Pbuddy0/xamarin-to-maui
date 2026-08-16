package maui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/universalforge/backend/internal/generator"
	"github.com/universalforge/backend/internal/ir"
)

type MAUIGenerator struct{}

func NewMAUIGenerator() *MAUIGenerator {
	return &MAUIGenerator{}
}

func (g *MAUIGenerator) Target() generator.TargetPlatform { return "maui" }
func (g *MAUIGenerator) TargetLang() string               { return "csharp" }
func (g *MAUIGenerator) TemplatesFS() map[string]string   { return nil }

func (g *MAUIGenerator) SupportsSourceFormat(sourceFormat string) bool {
	return sourceFormat == "csharp" || sourceFormat == "xaml"
}

func (g *MAUIGenerator) TypeMapper() func(sourceType string, sourcePlatform string) string {
	return mapTypeToCSharp
}

func mapTypeToCSharp(sourceType string, sourcePlatform string) string {
	base := sourceType
	if idx := strings.Index(base, "<"); idx != -1 {
		base = base[:idx]
	}
	base = strings.TrimSuffix(base, "[]")

	// C# sources carry their own type names (the API-mapping pass already
	// applied Xamarinâ†’MAUI renames); the Java-era aliases below must NOT
	// apply, e.g. Xamarin.Forms.Maps.Map must stay `Map`, not become
	// java.util.Map's `Dictionary`. Only names that cannot be C# identifiers
	// (java/kotlin prefixed or Java-only alias types) fall through to the
	// legacy table.
	if sourcePlatform == "csharp" {
		javaAlias := strings.HasPrefix(base, "java.") || strings.HasPrefix(base, "kotlin.")
		switch base {
		case "Integer", "Long", "Boolean", "Double", "Float", "Short", "Byte",
			"Character", "BigDecimal", "Any", "Object", "UUID", "Date",
			"ByteArray", "Void", "MutableList", "MutableDictionary", "HashMap":
			javaAlias = true
		}
		if !javaAlias {
			return strings.TrimSuffix(sourceType, "[]")
		}
	}

	switch base {
	case "String", "java.lang.String", "kotlin.String", "string":
		return "string"
	case "Int", "int", "Integer", "kotlin.Int", "java.lang.Integer":
		return "int"
	case "Long", "long", "kotlin.Long", "java.lang.Long":
		return "long"
	case "Double", "double", "kotlin.Double", "java.lang.Double":
		return "double"
	case "Float", "float", "kotlin.Float", "java.lang.Float":
		return "float"
	case "Boolean", "boolean", "bool", "kotlin.Boolean", "java.lang.Boolean":
		return "bool"
	case "Short", "short", "kotlin.Short":
		return "short"
	case "Byte", "byte", "kotlin.Byte", "sbyte":
		return "sbyte"
	case "Char", "char", "Character", "kotlin.Char":
		return "char"
	case "Decimal", "decimal", "BigDecimal", "java.math.BigDecimal":
		return "decimal"
	case "ArrayList", "java.util.List", "kotlin.collections.List",
		"MutableList", "kotlin.collections.MutableList", "ObservableCollection":
		return "ObservableCollection"
	case "List":
		return "List"
	case "Map", "HashMap", "java.util.Map", "kotlin.collections.Map",
		"Dictionary", "MutableDictionary":
		return "Dictionary"
	case "Set", "HashSet", "java.util.Set", "kotlin.collections.Set":
		return "HashSet"
	case "Any", "Object", "java.lang.Object", "kotlin.Any":
		return "object"
	case "void", "Void", "kotlin.Unit":
		return "void"
	case "Date", "java.util.Date", "java.time.Instant", "DateTime":
		return "DateTime"
	case "UUID", "java.util.UUID":
		return "Guid"
	case "ByteArray", "byte[]":
		return "byte[]"
	case "Task", "Kotlin.coroutines.Continuation":
		return "Task"
	case "Guid":
		return "Guid"
	case "Color":
		return "Color"
	case "BindableObject":
		return "BindableObject"
	}

	return base
}

func mapTypeRefToCSharp(tr *ir.TypeRef) string {
	if tr == nil {
		return "void"
	}

	base := mapTypeToCSharp(tr.RawName, "csharp")

	if tr.IsArray {
		if len(tr.GenericArgs) > 0 {
			elem := mapTypeRefToCSharp(tr.GenericArgs[0])
			return "ObservableCollection<" + elem + ">"
		}
		return "ObservableCollection<object>"
	}

	if len(tr.GenericArgs) > 0 {
		args := make([]string, len(tr.GenericArgs))
		for i, ga := range tr.GenericArgs {
			args[i] = mapTypeRefToCSharp(ga)
		}
		base += "<" + strings.Join(args, ", ") + ">"
	}

	if tr.IsOptional {
		if isValueType(base) {
			base += "?"
		}
	}

	return base
}

func isValueType(t string) bool {
	vt := map[string]bool{
		"int": true, "long": true, "double": true, "float": true,
		"bool": true, "char": true, "decimal": true, "short": true,
		"sbyte": true, "byte": true, "uint": true, "ulong": true,
		"int?": true, "long?": true, "double?": true, "float?": true,
		"bool?": true, "char?": true, "decimal?": true, "short?": true,
		"sbyte?": true, "byte?": true, "uint?": true, "ulong?": true,
	}
	return vt[strings.TrimSuffix(t, "?")]
}

func (g *MAUIGenerator) Generate(irData *ir.IR) ([]generator.GeneratedFile, error) {
	var files []generator.GeneratedFile

	appName := irData.Meta.AppName
	if appName == "" {
		appName = "App"
	}
	appNamePascal := generator.ToPascalCase(appName)

	files = append(files, g.generateProjectFile(appNamePascal, appName, false, false, false, false, false, false)...)

	appXaml := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8" ?>
<Application xmlns="http://schemas.microsoft.com/dotnet/2021/maui"
             xmlns:x="http://schemas.microsoft.com/winfx/2009/xaml"
             x:Class="%s.App"
             xmlns:toolkit="http://schemas.microsoft.com/dotnet/2022/maui/toolkit">
    <Application.Resources>
        <ResourceDictionary>
            <Color x:Key="primary">%s</Color>
            <Color x:Key="primaryDark">#6FA22E</Color>
            <Color x:Key="primaryLight">#91CA47</Color>
        </ResourceDictionary>
    </Application.Resources>
</Application>`, appNamePascal, primaryColor(irData))

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "MAUI", "App.xaml"),
		Content: appXaml,
	})

files = append(files, generateAppShellFiles(appNamePascal)...)

	files = append(files, g.generatePlatformFiles(appNamePascal)...)

	for _, screen := range irData.Screens {
		name := generator.ToPascalCase(screen.ID)
		viewFile := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8" ?>
<ContentPage xmlns="http://schemas.microsoft.com/dotnet/2021/maui"
             xmlns:x="http://schemas.microsoft.com/winfx/2009/xaml"
             xmlns:viewmodel="%s.ViewModels"
             x:Class="%s.Views.%sPage"
             Title="%s">
    <ContentPage.BindingContext>
        <viewmodel:%sViewModel />
    </ContentPage.BindingContext>
    <StackLayout Padding="20">
        <Label Text="%s"
               FontSize="24"
               FontAttributes="Bold"
               HorizontalOptions="Center" />
    </StackLayout>
</ContentPage>`, appNamePascal, appNamePascal, name, screen.Name, name, name)

		files = append(files, generator.GeneratedFile{
			Path:    filepath.Join("Views", name+"Page.xaml"),
			Content: viewFile,
		})

		viewCs := fmt.Sprintf(`namespace %s.Views;

public partial class %sPage : ContentPage
{
    public %sPage()
    {
        InitializeComponent();
    }
}
`, appNamePascal, name, name)

		files = append(files, generator.GeneratedFile{
			Path:    filepath.Join("Views", name+"Page.xaml.cs"),
			Content: viewCs,
		})
	}

	return files, nil
}

// azureSupportExclusions lists the deprecated Android Support packages that
// Microsoft.Azure.Mobile.Client 4.2.0 pulls in transitively. They are
// excluded with ExcludeAssets="all" to keep the build XA1039-free.
var azureSupportExclusions = []string{
	"Xamarin.Android.Support.Annotations",
	"Xamarin.Android.Support.AsyncLayoutInflater",
	"Xamarin.Android.Support.Collections",
	"Xamarin.Android.Support.Compat",
	"Xamarin.Android.Support.CoordinaterLayout",
	"Xamarin.Android.Support.Core.UI",
	"Xamarin.Android.Support.Core.Utils",
	"Xamarin.Android.Support.CursorAdapter",
	"Xamarin.Android.Support.CustomTabs",
	"Xamarin.Android.Support.CustomView",
	"Xamarin.Android.Support.DocumentFile",
	"Xamarin.Android.Support.DrawerLayout",
	"Xamarin.Android.Support.Interpolator",
	"Xamarin.Android.Support.Loader",
	"Xamarin.Android.Support.LocalBroadcastManager",
	"Xamarin.Android.Support.Print",
	"Xamarin.Android.Support.SlidingPaneLayout",
	"Xamarin.Android.Support.SwipeRefreshLayout",
	"Xamarin.Android.Support.VersionedParcelable",
	"Xamarin.Android.Support.ViewPager",
}

var azureArchExclusions = []string{
	"Xamarin.Android.Arch.Core.Common",
	"Xamarin.Android.Arch.Core.Runtime",
	"Xamarin.Android.Arch.Lifecycle.Common",
	"Xamarin.Android.Arch.Lifecycle.LiveData.Core",
	"Xamarin.Android.Arch.Lifecycle.LiveData",
	"Xamarin.Android.Arch.Lifecycle.Runtime",
	"Xamarin.Android.Arch.Lifecycle.ViewModel",
}

// scanProjectDependencies checks whether any migrated type imports
// Newtonsoft.Json, Azure Mobile Services, Azure SQLiteStore, or Maps
// namespaces, so the generated csproj can carry the matching
// PackageReferences.
func scanProjectDependencies(types map[string]*ir.TypeDecl) (usesNewtonsoft, usesAzure, usesAzureSQLite, usesMaps bool) {
	for _, td := range types {
		for _, ns := range td.Imports {
			switch {
			case strings.Contains(ns, "Newtonsoft"):
				usesNewtonsoft = true
			case strings.Contains(ns, "SQLiteStore"):
				usesAzureSQLite = true
			case strings.Contains(ns, "WindowsAzure") || strings.Contains(ns, "MobileService"):
				usesAzure = true
			case strings.Contains(ns, "Xamarin.Forms.Maps") || strings.Contains(ns, "Maui.Controls.Maps"):
				usesMaps = true
			}
		}
		if typeUsesMapsTypes(td) {
			usesMaps = true
		}
	}
	return
}

func (g *MAUIGenerator) generateProjectFile(appName, rawName string, usesNewtonsoft, usesAzure, usesAzureSQLite, usesMaps, usesGeocoder, usesCarouselPage bool) []generator.GeneratedFile {
	projectFile := fmt.Sprintf(`<Project Sdk="Microsoft.NET.Sdk">

  <PropertyGroup>
    <TargetFrameworks>net10.0-android;net10.0-ios;net10.0-maccatalyst</TargetFrameworks>
    <Nullable>enable</Nullable>
    <ImplicitUsings>disable</ImplicitUsings>
    <OutputType>Exe</OutputType>
    <UseMaui>true</UseMaui>
    <SingleProject>true</SingleProject>
    <SupportedOSPlatformVersion Condition="$([MSBuild]::GetTargetPlatformIdentifier('$(TargetFramework)')) == 'ios'">15.0</SupportedOSPlatformVersion>
    <SupportedOSPlatformVersion Condition="$([MSBuild]::GetTargetPlatformIdentifier('$(TargetFramework)')) == 'maccatalyst'">15.0</SupportedOSPlatformVersion>
    <SupportedOSPlatformVersion Condition="$([MSBuild]::GetTargetPlatformIdentifier('$(TargetFramework)')) == 'android'">21.0</SupportedOSPlatformVersion>

    <!-- App Info -->
    <ApplicationTitle>%s</ApplicationTitle>
    <ApplicationId>%s</ApplicationId>
    <ApplicationDisplayVersion>1.0</ApplicationDisplayVersion>
    <ApplicationVersion>1</ApplicationVersion>
    <ApplicationShortName>%s</ApplicationShortName>

    <!-- Android -->
    <AndroidAppManifest>Platforms\Android\AndroidManifest.xml</AndroidAppManifest>
    <AndroidSigningKeyStore>..\\KeyStore\\keystore.bks</AndroidSigningKeyStore>
    <AndroidSigningStorePass>password</AndroidSigningStorePass>

    <!-- iOS -->
    <IPodLibraryKind>Audio</IPodLibraryKind>
    <IosEntitlements>Platforms\\iOS\\Entitlements.plist</IosEntitlements>

    <!-- Windows -->
    <WindowsAppSDKVersion>1.5</WindowsAppSDKVersion>
    <WindowsMinVersion>10.0.17763.0</WindowsMinVersion>
    <WindowsTargetVersionMin>10.0.17763.0</WindowsTargetVersionMin>
    <WindowsTargetVersion>10.0.19041.0</WindowsTargetVersion>
    <GenerateWindowsStoreWrapperOnBuild>true</GenerateWindowsStoreWrapperOnBuild>
  </PropertyGroup>

  <ItemGroup>
    <MauiImageDirectory Include="Resources\Images" />
    <MauiFontEmbed Include="Resources\Fonts\*.ttf" />
    <MauiFontEmbed Include="Resources\Fonts\*.otf" />
    <MauiFontEmbed Include="Resources\Fonts\*.woff" />
    <MauiFontEmbed Include="Resources\Fonts\*.woff2" />
    <MauiAssetDirectory Include="Resources\Assets" />
    <MauiDataFileDirectory Include="Resources\Data" />
  </ItemGroup>

  <ItemGroup>
    <MauiXaml Include="Platforms\MAUI\App.xaml" />
    <MauiXaml Include="Platforms\MAUI\AppShell.xaml" />
    __MAUI_XAML_ITEMS__
  </ItemGroup>

  <ItemGroup>
    <PackageReference Include="Microsoft.Maui.Controls" Version="$(MauiVersion)" />
__EXTRA_PACKAGES__  </ItemGroup>

</Project>
`, appName, "com.companyname."+strings.ToLower(appName), appName)

	extraPkgs := ""
	if usesNewtonsoft {
		extraPkgs += `    <PackageReference Include="Newtonsoft.Json" Version="13.0.3" />` + "\n"
	}
	if usesAzure {
		extraPkgs += `    <PackageReference Include="Microsoft.Azure.Mobile.Client" Version="4.2.0" />` + "\n"
		// Microsoft.Azure.Mobile.Client (last shipped 2019) drags the
		// deprecated Xamarin.Android.Support.* / Xamarin.Android.Arch.*
		// packages in transitively, which are a hard error (XA1039) on
		// .NET 9+. Exclude every one of them: the Azure client still
		// compiles (its public surface is Support-agnostic) and the Support
		// assemblies never enter the build graph.
		for _, pkg := range azureSupportExclusions {
			extraPkgs += fmt.Sprintf(`    <PackageReference Include="%s" Version="28.0.0.3" ExcludeAssets="all" />`, pkg) + "\n"
		}
		for _, pkg := range azureArchExclusions {
			extraPkgs += fmt.Sprintf(`    <PackageReference Include="%s" Version="1.1.1.3" ExcludeAssets="all" />`, pkg) + "\n"
		}
	}
	if usesAzureSQLite {
		extraPkgs += `    <PackageReference Include="Microsoft.Azure.Mobile.Client.SQLiteStore" Version="4.2.0" />` + "\n"
	}
	// Microsoft.Maui.Controls.Maps is part of the MAUI workload and is
	// restored from the offline cache; the using for its types (Map, Pin,
	// Geocoder, Position) is emitted unconditionally (buildCSharpUsings),
	// so the package must be referenced unconditionally too.
	extraPkgs += `    <PackageReference Include="Microsoft.Maui.Controls.Maps" Version="$(MauiVersion)" />` + "\n"
	projectFile = strings.Replace(projectFile, "__EXTRA_PACKAGES__", extraPkgs, 1)

	projectGuid := "4c1b529c-5a3a-4c2a-9d7a-9f8a7b6c5d4e"
	projectFile = strings.Replace(projectFile, "maui", appName, 1)
	projectFile = strings.Replace(projectFile, "4c1b529c-5a3a-4c2a-9d7a-9f8a7b6c5d4e", projectGuid, 1)

	var files []generator.GeneratedFile
	files = append(files, generator.GeneratedFile{
		Path:    appName + ".csproj",
		Content: projectFile,
	})

	files = append(files, generator.GeneratedFile{
		Path:    "Platforms/Android/AndroidManifest.xml",
		Content: androidManifest(appName),
	})

	files = append(files, generateCompatShims(usesGeocoder, usesCarouselPage)...)

	return files
}

// generateCompatShims emits compatibility classes for Xamarin.Forms APIs that
// were removed from .NET MAUI and have no direct replacement:
//   - CarouselPage (removed in .NET 8) becomes a ContentPage subclass
//     exposing the old `Children` collection.
//   - Maps.Geocoder (removed in .NET 10) wraps the static Geocoding API with
//     the old instance-based surface (GetPositionsForAddressAsync).
//
// The shims live in the real MAUI namespaces so mapped source code compiles
// unchanged.
// generateCompatShims emits compatibility classes for Xamarin.Forms APIs that
// were removed in .NET MAUI but are still referenced by migrated code. Each shim
// is intentionally minimal (enough to compile); the migration target compiles
// against the MAUI surface, and these fill the specific removed-API holes that
// would otherwise be compile errors. They are only emitted when the
// corresponding removed API is in use (so App1 apps that never referenced them
// don't pay for them).
func generateCompatShims(usesGeocoder, usesCarouselPage bool) []generator.GeneratedFile {
	var files []generator.GeneratedFile
	if usesGeocoder {
		files = append(files, generator.GeneratedFile{
			Path: "Compat/Geocoder.cs",
			Content: `namespace Microsoft.Maui.Devices.Sensors
{
    using System.Collections.Generic;
    using System.Threading.Tasks;

    // Xamarin.Forms.Maps.Geocoder was removed in .NET MAUI. This shim
    // restores the instance-based surface on top of the Geocoding API.
    public class Geocoder : IGeocoding
    {
        public Task<IEnumerable<Location>> GetLocationsAsync(string address)
        {
            return Geocoding.GetLocationsAsync(address);
        }

        public Task<IEnumerable<Placemark>> GetPlacemarksAsync(double latitude, double longitude)
        {
            return Geocoding.GetPlacemarksAsync(latitude, longitude);
        }

        public Task<IEnumerable<Location>> GetPositionsForAddressAsync(string address)
        {
            return Geocoding.GetLocationsAsync(address);
        }
    }
}
`,
		})
	}
	if usesCarouselPage {
		files = append(files, generator.GeneratedFile{
			Path: "Compat/CarouselPage.cs",
			Content: `namespace Microsoft.Maui.Controls
{
    using System.Collections.Generic;

    // Xamarin.Forms.CarouselPage was removed in .NET MAUI. This shim keeps
    // the page-based carousel shape (ContentPage children, no templating).
    public class CarouselPage : ContentPage
    {
        public IList<ContentPage> Children { get; } = new List<ContentPage>();
    }
}
`,
		})
	}
	files = append(files, generator.GeneratedFile{
		Path: "Compat/WeakReferenceMessenger.cs",
		Content: `namespace CommunityToolkit.Mvvm.Messaging
{
    using System;
    using System.Threading.Tasks;

    // Xamarin.Forms.MessagingCenter has no direct .NET MAUI replacement; the
    // API-mapping pass rewrites MessagingCenter.Call/Send/Subscribe/Unsubscribe
    // to WeakReferenceMessenger. This shim provides a zero-dependency
    // (compile-only) stand-in for the messaging surface so migrated assemblies
    // build without pulling in the CommunityToolkit.Mvvm NuGet package; wire
    // up a real messenger implementation at runtime as needed.
    public class WeakReferenceMessenger
    {
        public static WeakReferenceMessenger Default = new WeakReferenceMessenger();

        public void Send<T>(T message) { }
        public void Send(object message) { }
        public void Send(object recipient, object message) { }
        public void Send<TMessage>(string messageId, TMessage message) { }

        public void Register<TMessage>(object recipient, Action<TMessage> action) { }
        public void Register<TMessage>(string messageId, object recipient, Action<object, TMessage> action) { }

        public void Unregister(object recipient) { }
        public void Unregister<TMessage>(object recipient) { }
    }
}
`,
	})
	return files
}

func generateAppShellFiles(appNamePascal string) []generator.GeneratedFile {
	var files []generator.GeneratedFile

	appCs := fmt.Sprintf(`namespace %s;

public partial class App : Application
{
    public App()
    {
        InitializeComponent();
    }

    protected override Window CreateWindow(IActivationState activationState)
    {
        return new Window(new AppShell());
    }
}
`, appNamePascal)

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "MAUI", "App.xaml.cs"),
		Content: appCs,
	})

	appShellXaml := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8" ?>
<TabBar xmlns="http://schemas.microsoft.com/dotnet/2021/maui"
        xmlns:x="http://schemas.microsoft.com/winfx/2009/xaml"
        xmlns:views="clr-namespace:%s.Views"
        x:Class="%s.AppShell">
</TabBar>`, appNamePascal, appNamePascal)

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "MAUI", "AppShell.xaml"),
		Content: appShellXaml,
	})

	appShellCs := fmt.Sprintf(`namespace %s;

public partial class AppShell : TabBar
{
    public AppShell()
    {
        InitializeComponent();
    }

    protected override void OnNavigating(object args)
    {
    }
}
`, appNamePascal)

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "MAUI", "AppShell.xaml.cs"),
		Content: appShellCs,
	})

	return files
}

func (g *MAUIGenerator) generatePlatformFiles(appName string) []generator.GeneratedFile {
	var files []generator.GeneratedFile

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "Android", "MainActivity.cs"),
		Content: androidMainActivity(appName),
	})

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "iOS", "AppDelegate.cs"),
		Content: iOSAppDelegate(appName),
	})

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "macOS", "AppDelegate.cs"),
		Content: macOSAppDelegate(appName),
	})

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "Windows", "App.xaml"),
		Content: windowsAppXaml(appName),
	})

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "Windows", "App.xaml.cs"),
		Content: windowsAppCs(appName),
	})

	return files
}

type mauiCategory int

const (
	catModel mauiCategory = iota
	catView
	catViewModel
	catEnum
	catInterface
	catApp
)

func classifyType(td *ir.TypeDecl) mauiCategory {
	sc := strings.ToLower(td.Superclass)
	switch {
	case strings.Contains(sc, "contentpage"), strings.Contains(sc, "page"):
		return catView
	case strings.Contains(sc, "application"):
		return catApp
	case strings.Contains(sc, "viewmodel"):
		return catViewModel
	case td.Kind == ir.TypeEnum:
		return catEnum
	case td.Kind == ir.TypeInterface:
		return catInterface
	}

	if td.Superclass != "" && !strings.Contains(sc, "page") && !strings.Contains(sc, "contentpage") {
		return catModel
	}

	lower := strings.ToLower(td.Name)
	if hasViewLifecycleOverride(td) || strings.HasSuffix(lower, "view") ||
		strings.HasSuffix(lower, "page") || strings.HasSuffix(lower, "mapview") {
		return catView
	}
	return catModel
}

func hasViewLifecycleOverride(td *ir.TypeDecl) bool {
	for _, m := range td.Methods {
		if m.Name == "OnAppearing" || m.Name == "OnDisappearing" ||
			m.Name == "OnBackButtonPressed" {
			return true
		}
	}
	return false
}

func cSharpFilePath(td *ir.TypeDecl, cat mauiCategory) string {
	name := generator.ToPascalCase(td.Name)
	switch cat {
	case catView:
		return filepath.Join("Views", name+".xaml.cs")
	case catViewModel:
		return filepath.Join("ViewModels", name+"ViewModel.cs")
	case catEnum:
		return filepath.Join("Models", name+".cs")
	case catInterface:
		return filepath.Join("Models", name+".cs")
	case catApp:
		return filepath.Join("Platforms", "MAUI", name+".cs")
	default:
		return filepath.Join("Models", name+".cs")
	}
}

func generateCSharpForType(td *ir.TypeDecl, path string) (*generator.GeneratedFile, error) {
	if td.Name == "" {
		return nil, nil
	}

	cat := classifyType(td)
	var content string
	var err error

	switch cat {
	case catView:
		content, err = generateCSharpView(td)
	case catViewModel:
		content, err = generateCSharpViewModel(td)
	case catEnum:
		content, err = generateCSharpEnum(td)
	case catInterface:
		content, err = generateCSharpInterface(td)
	case catApp:
		content, err = generateCSharpApp(td)
	default:
		content, err = generateCSharpModel(td)
	}

	if err != nil {
		return nil, err
	}

	return &generator.GeneratedFile{
		Path:    path,
		Content: content,
	}, nil
}

func buildCSharpUsings(td *ir.TypeDecl) string {
	var imports []string
	imports = append(imports, "using System;")
	imports = append(imports, "using System.Collections.Generic;")
	imports = append(imports, "using System.Collections.ObjectModel;")
	imports = append(imports, "using System.ComponentModel;")
	imports = append(imports, "using System.Runtime.CompilerServices;")
	imports = append(imports, "using System.Globalization;")
	// Commonly referenced namespaces that the decompiler cannot infer from
	// the stripped method bodies (System.* usings are deliberately dropped
	// from source imports, and body-local identifiers like `Debug`,
	// `Thickness`, `Color`, LINQ query syntax need their usings).
	imports = append(imports, "using System.Diagnostics;")
	imports = append(imports, "using System.Linq;")
	imports = append(imports, "using System.Threading.Tasks;")
	imports = append(imports, "using Microsoft.Maui;")
	imports = append(imports, "using Microsoft.Maui.Graphics;")

	switch classifyType(td) {
	case catView:
		imports = append(imports, "using Microsoft.Maui.Controls;")
		imports = append(imports, "using Microsoft.Maui.Controls.Xaml;")
	case catViewModel:
		imports = append(imports, "using Microsoft.Maui.Controls;")
		imports = append(imports, "using System.ComponentModel;")
		imports = append(imports, "using System.Windows.Input;")
	case catApp:
		imports = append(imports, "using Microsoft.Maui.Controls;")
	default:
		// Models and interfaces may reference MAUI control/event types
		// (ListView.ItemTappedEventArgs, Layout, Command, Map, Pin).
		imports = append(imports, "using Microsoft.Maui.Controls;")
	}

	if hasAsyncMethods(td) {
		imports = append(imports, "using System.Threading.Tasks;")
	}

	var hasProjectUsing map[string]bool
	// Maps types (Map, Pin, Geocoder, Position) come from the MAUI
	// workload's Controls.Maps assembly plus the Maui.Maps and
	// Devices.Sensors namespaces (MapSpan, Distance, Location). The package
	// reference is always emitted (see generateProjectFile), so the usings
	// are unconditional too — body-local references (e.g. `Geocoder` inside
	// a method) would otherwise miss the namespace.
	if classifyType(td) != catEnum {
		hasProjectUsing = make(map[string]bool)
		for _, i := range imports {
			hasProjectUsing[i] = true
		}
		hasProjectUsing["using Microsoft.Maui.Controls.Maps;"] = true
		imports = append(imports, "using Microsoft.Maui.Controls.Maps;")
		hasProjectUsing["using Microsoft.Maui.Maps;"] = true
		imports = append(imports, "using Microsoft.Maui.Maps;")
		hasProjectUsing["using Microsoft.Maui.Devices.Sensors;"] = true
		imports = append(imports, "using Microsoft.Maui.Devices.Sensors;")
	}
	for _, ns := range td.Imports {
		mapped := mapCSharpNamespace(ns)
		usingLine := "using " + mapped + ";"
		if hasProjectUsing == nil {
			hasProjectUsing = make(map[string]bool)
			for _, i := range imports {
				hasProjectUsing[i] = true
			}
		}
		if hasProjectUsing[usingLine] {
			continue
		}
		hasProjectUsing[usingLine] = true
		imports = append(imports, usingLine)
	}

	// `MenuItem` exists in both Microsoft.Maui.Controls and app models
	// (e.g. MobileCRM.Shared.Models.MenuItem). When the type references a
	// bare `MenuItem` and the project defines one, alias the project's type
	// so the generated code is unambiguous.
	if typeUsesBareName(td, "MenuItem") {
		for _, ns := range td.Imports {
			mapped := mapCSharpNamespace(ns)
			if !strings.HasSuffix(strings.ToLower(mapped), ".models") &&
				!strings.HasSuffix(strings.ToLower(mapped), ".model") {
				continue
			}
			alias := "using MenuItem = " + mapped + ".MenuItem;"
			if hasProjectUsing != nil && hasProjectUsing[alias] {
				break
			}
			if hasProjectUsing == nil {
				hasProjectUsing = make(map[string]bool)
				for _, i := range imports {
					hasProjectUsing[i] = true
				}
			}
			hasProjectUsing[alias] = true
			imports = append(imports, alias)
			break
		}
	}

	return strings.Join(imports, "\n")
}

// typeUsesBareName reports whether any field type, method parameter type,
// or method return type of td names the given bare (non-qualified) type.
func typeUsesBareName(td *ir.TypeDecl, name string) bool {
	var check func(r *ir.TypeRef) bool
	check = func(r *ir.TypeRef) bool {
		if r == nil {
			return false
		}
		if r.RawName == name || strings.HasSuffix(r.RawName, "."+name) {
			return true
		}
		for _, a := range r.GenericArgs {
			if check(a) {
				return true
			}
		}
		return false
	}
	for _, f := range td.Fields {
		if check(f.Type) {
			return true
		}
	}
	for _, m := range td.Methods {
		if check(m.ReturnType) {
			return true
		}
		for _, p := range m.Params {
			if check(p.Type) {
				return true
			}
		}
	}
	return false
}

// typeUsesMapsTypes reports whether any field/method signature of td names a
// Microsoft.Maui.Controls.Maps type (Map, Pin, Geocoder, Position).
func typeUsesMapsTypes(td *ir.TypeDecl) bool {
	check := func(r *ir.TypeRef) bool {
		for r != nil {
			switch r.RawName {
			case "Map", "Pin", "Geocoder", "Position", "Pins":
				return true
			}
			if len(r.GenericArgs) == 0 {
				return false
			}
			r = r.GenericArgs[0]
		}
		return false
	}
	for _, f := range td.Fields {
		if check(f.Type) {
			return true
		}
	}
	for _, m := range td.Methods {
		if check(m.ReturnType) {
			return true
		}
		for _, p := range m.Params {
			if check(p.Type) {
				return true
			}
		}
	}
	return false
}

// mapCSharpNamespace applies Xamarinâ†’MAUI namespace substitutions to a
// project-level using directive. Namespaces not in the mapping table (e.g.
// MobileCRM.Shared.Models) pass through unchanged.
func mapCSharpNamespace(ns string) string {
	switch {
	case ns == "Xamarin.Forms":
		return "Microsoft.Maui.Controls"
	case strings.HasPrefix(ns, "Xamarin.Forms."):
		return "Microsoft.Maui.Controls." + strings.TrimPrefix(ns, "Xamarin.Forms.")
	case strings.HasPrefix(ns, "Xamarin.Essentials"):
		return "Microsoft.Maui.Essentials" + strings.TrimPrefix(ns, "Xamarin.Essentials")
	default:
		return ns
	}
}

func hasAsyncMethods(td *ir.TypeDecl) bool {
	for _, m := range td.Methods {
		if m.ReturnType != nil && strings.Contains(strings.ToLower(m.ReturnType.RawName), "task") {
			return true
		}
		if m.Name != "" && strings.Contains(strings.ToLower(m.Name), "async") {
			return true
		}
	}
	return false
}

func visibilityCSharp(v ir.Visibility) string {
	switch v {
	case ir.VisPublic:
		return "public"
	case ir.VisProtected:
		return "protected"
	case ir.VisInternal:
		return "internal"
	default:
		return "private"
	}
}

func genericParamsString(gp []*ir.TypeParam) string {
	if len(gp) == 0 {
		return ""
	}
	var parts []string
	for _, p := range gp {
		parts = append(parts, p.Name)
	}
	return "<" + strings.Join(parts, ", ") + ">"
}

// remapFieldInitText applies small textual remaps to raw field initializer
// text captured from source. These fragments are not parsed into IR (they
// are stored as verbatim literals), so Xamarin→MAUI type/member renames that
// the API pass would normally apply are applied here.
func remapFieldInitText(s string) string {
	s = strings.ReplaceAll(s, "Color.White", "Colors.White")
	s = strings.ReplaceAll(s, "Color.Black", "Colors.Black")
	s = strings.ReplaceAll(s, "Color.Red", "Colors.Red")
	s = strings.ReplaceAll(s, "Color.Green", "Colors.Green")
	s = strings.ReplaceAll(s, "Color.Blue", "Colors.Blue")
	s = strings.ReplaceAll(s, "Color.Gray", "Colors.Gray")
	s = strings.ReplaceAll(s, "Color.Yellow", "Colors.Yellow")
	s = strings.ReplaceAll(s, "Color.Cyan", "Colors.Cyan")
	s = strings.ReplaceAll(s, "Color.Magenta", "Colors.Magenta")
	s = strings.ReplaceAll(s, "new Position(", "new Location(")
	return s
}

func renderCSharpField(f *ir.FieldDecl) string {
	if f.IsEvent {
		return fmt.Sprintf("%s event %s %s;",
			visibilityCSharp(f.Visibility),
			mapTypeRefToCSharp(f.Type),
			f.Name)
	}
	if f.IsStatic || f.IsFinal || f.IsConst {
		// const/readonly/static members keep their declaration shape: no
		// { get; set; } accessors, and the original initializer text is
		// preserved when the parser captured it.
		init := ""
		if f.Default != nil {
			init = " = " + remapFieldInitText(generateExpr(f.Default))
		}
		if f.IsConst {
			return fmt.Sprintf("%s const %s %s%s;",
				visibilityCSharp(f.Visibility),
				mapTypeRefToCSharp(f.Type),
				f.Name, init)
		}
		prefix := "static"
		if f.IsStatic {
			prefix = "static"
		}
		if f.IsFinal {
			if f.IsStatic {
				prefix = "static readonly"
			} else {
				prefix = "readonly"
			}
		}
		return fmt.Sprintf("%s %s %s %s%s;",
			visibilityCSharp(f.Visibility),
			prefix,
			mapTypeRefToCSharp(f.Type),
			f.Name, init)
	}
	return fmt.Sprintf("%s %s %s { get; set; }",
		visibilityCSharp(f.Visibility),
		mapTypeRefToCSharp(f.Type),
		f.Name)
}

func generateCSharpModel(td *ir.TypeDecl) (string, error) {
	var sb strings.Builder
	sb.WriteString(buildCSharpUsings(td))
	sb.WriteString("\n\n")

	sb.WriteString(fmt.Sprintf("namespace %s\n{\n", td.Package))
	abs := ""
	if td.IsAbstract {
		abs = " abstract"
	}
	sb.WriteString(fmt.Sprintf("    %s%s class %s%s", visibilityCSharp(td.Visibility), abs, td.Name, genericParamsString(td.GenericParams)))
	if td.Superclass != "" {
		sb.WriteString(" : " + td.Superclass)
	}
	sb.WriteString("\n")
	sb.WriteString("    {\n")

	for _, f := range td.Fields {
		sb.WriteString("        " + renderCSharpField(f) + "\n")
	}

	for _, m := range td.Methods {
		methodStr, err := generateCSharpMethodConditional(m, td.Name)
		if err != nil {
			return "", err
		}
		if methodStr != "" {
			sb.WriteString("\n")
			sb.WriteString(methodStr)
		}
	}

	sb.WriteString("    }\n")
	sb.WriteString("}\n")
	return sb.String(), nil
}

func generateCSharpEnum(td *ir.TypeDecl) (string, error) {
	var sb strings.Builder
	sb.WriteString(buildCSharpUsings(td))
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("namespace %s\n{\n", td.Package))
	sb.WriteString(fmt.Sprintf("    public enum %s\n", td.Name))
	sb.WriteString("    {\n")
	for i, f := range td.Fields {
		if i > 0 {
			sb.WriteString(",\n")
		}
		sb.WriteString(fmt.Sprintf("        %s", f.Name))
	}
	sb.WriteString("\n    }\n")
	sb.WriteString("}\n")
	return sb.String(), nil
}

func generateCSharpInterface(td *ir.TypeDecl) (string, error) {
	var sb strings.Builder
	sb.WriteString(buildCSharpUsings(td))
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("namespace %s\n{\n", td.Package))
	sb.WriteString(fmt.Sprintf("    public interface %s\n", td.Name))
	sb.WriteString("    {\n")
	for _, m := range td.Methods {
		sb.WriteString(fmt.Sprintf("        %s %s(", mapTypeRefToCSharp(m.ReturnType), m.Name))
		params := make([]string, len(m.Params))
		for i, p := range m.Params {
			params[i] = fmt.Sprintf("%s %s", mapTypeRefToCSharp(p.Type), p.Name)
		}
		sb.WriteString(strings.Join(params, ", "))
		sb.WriteString(");\n")
	}
	sb.WriteString("    }\n")
	sb.WriteString("}\n")
	return sb.String(), nil
}

func generateCSharpApp(td *ir.TypeDecl) (string, error) {
	var sb strings.Builder
	sb.WriteString("using Microsoft.Maui.Controls;\n\n")
	sb.WriteString(fmt.Sprintf("namespace %s\n{\n", td.Package))
	sb.WriteString(fmt.Sprintf("    public partial class %s%s : Application\n", td.Name, genericParamsString(td.GenericParams)))
	sb.WriteString("    {\n")
	sb.WriteString("        public " + td.Name + "() : base()\n        {\n")
	sb.WriteString("            InitializeComponent();\n")
	if td.PlatformHints != nil {
		if td.PlatformHints.IOSComponent == "appdelegate" {
			sb.WriteString("            MainPage = new AppShell();\n")
		}
	}
	sb.WriteString("        }\n")

	for _, m := range td.Methods {
		if m.Name == "OnStart" || m.Name == "OnSleep" || m.Name == "OnResume" {
			methodStr, err := generateCSharpMethodConditional(m, td.Name)
			if err != nil {
				return "", err
			}
			if methodStr != "" {
				sb.WriteString("\n")
				sb.WriteString(strings.ReplaceAll(methodStr, "private", "protected"))
			}
		}
	}

	sb.WriteString("    }\n")
	sb.WriteString("}\n")
	return sb.String(), nil
}

func generateCSharpView(td *ir.TypeDecl) (string, error) {
	var sb strings.Builder
	usings := buildCSharpUsings(td)
	sb.WriteString(usings)
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("namespace %s\n{\n", td.Package))
	superclass := td.Superclass
	if superclass == "" {
		superclass = "ContentPage"
	}
	sb.WriteString(fmt.Sprintf("    [XamlCompilation(XamlCompilationOptions.Compile)]\n"))
	sb.WriteString(fmt.Sprintf("    public partial class %s%s : %s\n", td.Name, genericParamsString(td.GenericParams), superclass))
	sb.WriteString("    {\n")

	for _, f := range td.Fields {
		sb.WriteString("        " + renderCSharpField(f) + "\n")
	}

	for _, m := range td.Methods {
		methodStr, err := generateCSharpMethodConditional(m, td.Name)
		if err != nil {
			return "", err
		}
		if methodStr != "" {
			sb.WriteString("\n")
			sb.WriteString(methodStr)
		}
	}

	sb.WriteString("    }\n")
	sb.WriteString("}\n")
	return sb.String(), nil
}

func generateCSharpViewModel(td *ir.TypeDecl) (string, error) {
	var sb strings.Builder
	sb.WriteString(buildCSharpUsings(td))
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("namespace %s\n{\n", td.Package))
	superclass := td.Superclass
	if superclass == "" {
		superclass = "INotifyPropertyChanged"
	}
	sb.WriteString(fmt.Sprintf("    public class %s%s : %s\n", td.Name, genericParamsString(td.GenericParams), superclass))
	sb.WriteString("    {\n")

	seenBacking := make(map[string]bool)
	for _, f := range td.Fields {
		if f.IsStatic || f.IsFinal {
			sb.WriteString("\n        " + renderCSharpField(f) + "\n")
			continue
		}
		backing := "_" + strings.ToLower(f.Name)
		if seenBacking[backing] {
			backing = "_" + f.Name
		}
		seenBacking[backing] = true
		sb.WriteString(fmt.Sprintf("\n        private %s %s;\n",
			mapTypeRefToCSharp(f.Type),
			backing))
		sb.WriteString(fmt.Sprintf("        public %s %s\n",
			mapTypeRefToCSharp(f.Type),
			f.Name))
		sb.WriteString("        {\n")
		sb.WriteString("            get => " + backing + ";\n")
		sb.WriteString("            set\n")
		sb.WriteString("            {\n")
		sb.WriteString("                " + backing + " = value;\n")
		sb.WriteString(fmt.Sprintf("                OnPropertyChanged(nameof(%s));\n", f.Name))
		sb.WriteString("            }\n")
		sb.WriteString("        }\n")
	}

	for _, m := range td.Methods {
		methodStr, err := generateCSharpMethodConditional(m, td.Name)
		if err != nil {
			return "", err
		}
		if methodStr != "" {
			sb.WriteString("\n")
			sb.WriteString(methodStr)
		}
	}

	if td.Superclass == "" {
		sb.WriteString("\n        public event PropertyChangedEventHandler PropertyChanged;\n\n")
		sb.WriteString("        protected virtual void OnPropertyChanged([CallerMemberName] string propertyName = null)\n")
		sb.WriteString("        {\n")
		sb.WriteString("            PropertyChanged?.Invoke(this, new PropertyChangedEventArgs(propertyName));\n")
		sb.WriteString("        }\n")
	}
	sb.WriteString("    }\n")
	sb.WriteString("}\n")
	return sb.String(), nil
}

// platformDirectiveForMethod classifies a method by the platform-specific
// types it references (from source `#if __IOS__` / `#if __ANDROID__`
// regions, whose directives the regex decompiler drops). Returns an empty
// string when the method is platform-agnostic.
func platformDirectiveForMethod(methodStr string) string {
	if strings.Contains(methodStr, "global::Android") ||
		strings.Contains(methodStr, "Android.Graphics") ||
		strings.Contains(methodStr, "Android.OS") ||
		strings.Contains(methodStr, "Java.Lang") {
		return "ANDROID"
	}
	if strings.Contains(methodStr, "UIColor") ||
		strings.Contains(methodStr, "CGColor") ||
		strings.Contains(methodStr, "UIImage") ||
		strings.Contains(methodStr, "UIViewController") ||
		strings.Contains(methodStr, "NSString") {
		return "IOS || MACCATALYST"
	}
	return ""
}

// isVoidReturnType reports whether a method's return type is void/Task/Task<T>
// where the body does not require an explicit return value.
func isVoidReturnType(rt *ir.TypeRef) bool {
	if rt == nil {
		return true
	}
	raw := strings.ToLower(rt.RawName)
	return raw == "void" || raw == "void?" || raw == "unit" || rt == ir.TypeVoid
}

func isRemovedExpr(e ir.Expr) bool {
	if e == nil {
		return false
	}
	switch x := e.(type) {
	case *ir.RemovedExpr:
		return true
	case *ir.CallExpr:
		for _, a := range x.Args {
			if isRemovedExpr(a) {
				return true
			}
		}
		if isRemovedExpr(x.Receiver) {
			return true
		}
	}
	return false
}

func removedExprAPI(e ir.Expr) string {
	switch x := e.(type) {
	case *ir.RemovedExpr:
		return x.API
	case *ir.CallExpr:
		for _, a := range x.Args {
			if api := removedExprAPI(a); api != "" {
				return api
			}
		}
		if a := removedExprAPI(x.Receiver); a != "" {
			return a
		}
	}
	return ""
}

func generateCSharpMethodConditional(m *ir.MethodDecl, typeName string) (string, error) {
	methodStr, err := generateCSharpMethod(m, typeName)
	if err != nil || methodStr == "" {
		return methodStr, err
	}
	if d := platformDirectiveForMethod(methodStr); d != "" {
		methodStr = "#if " + d + "\n" + methodStr + "\n#endif\n"
	}
	return methodStr, nil
}

func generateCSharpMethod(m *ir.MethodDecl, typeName string) (string, error) {
	var sb strings.Builder

	visibility := visibilityCSharp(m.Visibility)
	if m.IsStatic {
		visibility += " static"
	}
	if m.IsAbstract {
		visibility += " abstract"
	}
	if m.IsOverride {
		visibility += " override"
	}

	isAsync := false
	for _, a := range m.Annotations {
		if a.Name == "Async" {
			isAsync = true
			break
		}
	}
	if isAsync {
		visibility += " async"
	}

	returnType := mapTypeRefToCSharp(m.ReturnType)
	// Conversion operators (`implicit operator ConvertedColor(int hex)`) are
	// class-named but carry the "operator" keyword set in the return type and
	// the conversion target type in the method name. They must be detected
	// before the constructor check (a target type matching the class name
	// must NOT render as a static constructor) and emitted in operator syntax.
	isOperator := strings.Contains(strings.ToLower(returnType), "operator")
	isConstructor := !isOperator && strings.EqualFold(m.Name, typeName)

	paramStrs := make([]string, len(m.Params))
	for i, p := range m.Params {
		paramStrs[i] = fmt.Sprintf("%s %s", mapTypeRefToCSharp(p.Type), p.Name)
	}

	if isConstructor {
		sb.WriteString(fmt.Sprintf("        %s %s(%s)\n",
			visibility, m.Name, strings.Join(paramStrs, ", ")))
	} else if isOperator {
		// returnType holds the keyword set ("implicit operator") and m.Name
		// holds the conversion target type — operator syntax needs both.
		sb.WriteString(fmt.Sprintf("        %s %s %s(%s)\n",
			visibility, returnType, m.Name, strings.Join(paramStrs, ", ")))
	} else {
		sb.WriteString(fmt.Sprintf("        %s %s %s(%s)\n",
			visibility, returnType, m.Name, strings.Join(paramStrs, ", ")))
	}

	if m.Body != nil && len(m.Body.Stmts) > 0 {
		sb.WriteString("        {\n")
		bodyStr, err := generateStmtBody(m.Body, 3)
		if err != nil {
			return "", err
		}
		sb.WriteString(bodyStr)
		sb.WriteString("        }\n")
	} else {
		if isAsync || isVoidReturnType(m.ReturnType) {
			sb.WriteString("        { }\n")
		} else {
			sb.WriteString(fmt.Sprintf("        { return default(%s); }\n", returnType))
		}
	}

	return sb.String(), nil
}

func generateStmtBody(body *ir.BlockStmt, indent int) (string, error) {
	if body == nil {
		body = &ir.BlockStmt{}
	}
	var sb strings.Builder
	pad := strings.Repeat("    ", indent)

	for _, stmt := range body.Stmts {
		stmtStr, err := generateStmt(stmt, indent)
		if err != nil {
			return "", err
		}
		if stmtStr != "" {
			sb.WriteString(pad + stmtStr)
			sb.WriteString("\n")
		}
	}

	return sb.String(), nil
}

func generateStmt(stmt ir.Stmt, indent int) (string, error) {
	pad := strings.Repeat("    ", indent)

	switch s := stmt.(type) {
	case *ir.ExprStmt:
		if isRemovedExpr(s.Expr) {
			return fmt.Sprintf("// removed MAUI API: %s", removedExprAPI(s.Expr)), nil
		}
		return generateExpr(s.Expr) + ";", nil
	case *ir.VarDeclStmt:
		if s.Type != nil && s.Type.RawName != "Any" && s.Type.RawName != "var" {
			return fmt.Sprintf("%s %s = %s;", mapTypeRefToCSharp(s.Type), s.Name, generateExpr(s.Value)), nil
		}
		return fmt.Sprintf("var %s = %s;", s.Name, generateExpr(s.Value)), nil
	case *ir.ReturnStmt:
		if s.Value == nil {
			return "return;", nil
		}
		if isRemovedExpr(s.Value) {
			return fmt.Sprintf("return null; // removed MAUI API: %s", removedExprAPI(s.Value)), nil
		}
		return fmt.Sprintf("return %s;", generateExpr(s.Value)), nil
	case *ir.AssignStmt:
		if isRemovedExpr(s.Target) {
			return fmt.Sprintf("// removed MAUI API: %s = <dropped>", removedExprAPI(s.Target)), nil
		}
		target := generateExpr(s.Target)
		val := generateExpr(s.Value)
		return fmt.Sprintf("%s %s %s;", target, s.Op, val), nil
	case *ir.IfStmt:
		result := fmt.Sprintf("if (%s) {", generateExpr(s.Cond))
		thenBody, _ := generateStmtBody(s.Then, indent+1)
		result += "\n" + thenBody + pad + "}"
		if s.Else != nil {
			elseBody, _ := generateStmtBody(s.Else, indent+1)
			result += " else {\n" + elseBody + pad + "}"
		}
		return result, nil
	case *ir.ForStmt:
		var initStr, condStr, postStr string
		if s.Init != nil {
			initStr, _ = generateStmt(s.Init, 0)
			initStr = strings.TrimSuffix(initStr, ";")
		}
		if s.Cond != nil {
			condStr = generateExpr(s.Cond)
		}
		if s.Post != nil {
			postStr, _ = generateStmt(s.Post, 0)
			postStr = strings.TrimSuffix(postStr, ";")
		}
		result := fmt.Sprintf("for (%s; %s; %s) {", initStr, condStr, postStr)
		body, _ := generateStmtBody(s.Body, indent+1)
		result += "\n" + body + pad + "}"
		return result, nil
	case *ir.ForEachStmt:
		varType := "var"
		if s.VarType != nil && s.VarType.RawName != "Any" {
			varType = mapTypeRefToCSharp(s.VarType)
		}
		result := fmt.Sprintf("foreach (%s %s in %s) {", varType, s.VarName, generateExpr(s.Iterable))
		body, _ := generateStmtBody(s.Body, indent+1)
		result += "\n" + body + pad + "}"
		return result, nil
	case *ir.WhileStmt:
		result := fmt.Sprintf("while (%s) {", generateExpr(s.Cond))
		body, _ := generateStmtBody(s.Body, indent+1)
		result += "\n" + body + pad + "}"
		return result, nil
	case *ir.DoWhileStmt:
		result := "do {"
		body, _ := generateStmtBody(s.Body, indent+1)
		result += "\n" + body + pad + "} " + fmt.Sprintf("while (%s);", generateExpr(s.Cond))
		return result, nil
	case *ir.TryCatchStmt:
		result := "try {"
		tryBody, _ := generateStmtBody(s.Try, indent+1)
		result += "\n" + tryBody + pad + "}"
		for _, catch := range s.Catch {
			catchType := ""
			if catch.VarType != nil && catch.VarType.RawName != "" && catch.VarType.RawName != "void" {
				catchType = mapTypeRefToCSharp(catch.VarType)
			}
			catchVar := catch.VarName
			if catchType != "" {
				if catchVar == "" {
					catchStr := "catch (" + catchType + ") {"
					catchBody, _ := generateStmtBody(catch.Body, indent+1)
					result += "\n" + pad + catchStr + "\n" + catchBody + pad + "}"
				} else {
					catchStr := "catch (" + catchType + " " + catchVar + ") {"
					catchBody, _ := generateStmtBody(catch.Body, indent+1)
					result += "\n" + pad + catchStr + "\n" + catchBody + pad + "}"
				}
			} else {
				catchStr := "catch {"
				catchBody, _ := generateStmtBody(catch.Body, indent+1)
				result += "\n" + pad + catchStr + "\n" + catchBody + pad + "}"
			}
		}
		if s.Finally != nil {
			finallyBody, _ := generateStmtBody(s.Finally, indent+1)
			result += "\n" + pad + "finally {" + "\n" + finallyBody + pad + "}"
		}
		return result, nil
	case *ir.SwitchStmt:
		result := fmt.Sprintf("switch (%s)", generateExpr(s.Value))
		result += "\n" + pad + "{"
		for _, c := range s.Cases {
			if c.IsDefault {
				result += "\n" + strings.Repeat("    ", indent+1) + "default:"
			} else {
				for i, v := range c.Values {
					if i > 0 {
						result += "\n" + strings.Repeat("    ", indent+1) + "case " + generateExpr(v) + ":"
					} else {
						result += "\n" + strings.Repeat("    ", indent+1) + "case " + generateExpr(v) + ":"
					}
				}
			}
			caseBody, _ := generateStmtBody(c.Body, indent+1)
			pad1 := strings.Repeat("    ", indent+1)
			result += "\n" + pad1 + "{\n" + caseBody + pad1 + "}"
			result += "\n" + strings.Repeat("    ", indent)
		}
		result += "\n" + pad + "}"
		return result, nil
	case *ir.BreakStmt:
		return "break;", nil
	case *ir.ContinueStmt:
		return "continue;", nil
	case *ir.ThrowStmt:
		return fmt.Sprintf("throw %s;", generateExpr(s.Value)), nil
	case *ir.UsingStmt:
		if s.Decl != nil && s.Body == nil {
			declStr := generateExpr(s.Decl)
			return fmt.Sprintf("using %s;", declStr), nil
		}
		if s.Decl != nil {
			declStr := generateExpr(s.Decl)
			body, _ := generateStmtBody(s.Body, indent+1)
			return fmt.Sprintf("using (%s)\n%s%s%s", declStr,
				strings.Repeat("    ", indent+1)+"{\n", body,
				strings.Repeat("    ", indent+1)+"}"), nil
		}
		body, _ := generateStmtBody(s.Body, indent+1)
		return "\n" + strings.Repeat("    ", indent+1) + "{\n" + body + strings.Repeat("    ", indent+1) + "}", nil
	case *ir.LockStmt:
		lockStr := generateExpr(s.LockExpr)
		body, _ := generateStmtBody(s.Body, indent+1)
		return fmt.Sprintf("lock (%s)\n%s%s%s", lockStr,
			strings.Repeat("    ", indent+1)+"{\n", body,
			strings.Repeat("    ", indent+1)+"}"), nil
	case *ir.TupleDeconstructStmt:
		var names []string
		for _, n := range s.VarNames {
			names = append(names, n)
		}
		return fmt.Sprintf("var (%s) = %s;", strings.Join(names, ", "), generateExpr(s.Value)), nil
	case *ir.LocalFunctionDecl:
		var params []string
		for _, p := range s.Params {
			pt := "var"
			if p.Type != nil && p.Type.RawName != "Any" {
				pt = mapTypeRefToCSharp(p.Type)
			}
			params = append(params, fmt.Sprintf("%s %s", pt, p.Name))
		}
		retType := "void"
		if s.ReturnType != nil && s.ReturnType.RawName != "Any" && s.ReturnType.RawName != "void" {
			retType = mapTypeRefToCSharp(s.ReturnType)
		}
		result := fmt.Sprintf("%s %s(%s)", retType, s.Name, strings.Join(params, ", "))
		body, _ := generateStmtBody(s.Body, indent+1)
		result += "\n" + strings.Repeat("    ", indent) + "{\n" + body + pad + "}"
		return result, nil
	case *ir.ConditionalBlockStmt:
		var parts []string
		parts = append(parts, s.Directive)
		if s.Body != nil {
			body, _ := generateStmtBody(s.Body, indent+1)
			parts = append(parts, body)
		}
		if s.ElseBody != nil {
			parts = append(parts, "#else")
			elseBody, _ := generateStmtBody(s.ElseBody, indent+1)
			parts = append(parts, elseBody)
		}
		parts = append(parts, "#endif")
		return strings.Join(parts, "\n"), nil
	case *ir.BlockStmt:
		body, _ := generateStmtBody(s, indent)
		return body, nil
	default:
		return "// TODO: " + fmt.Sprintf("%T", stmt), nil
	}
}

func generateExpr(e ir.Expr) string {
	if e == nil {
		return ""
	}
	switch expr := e.(type) {
	case *ir.Ident:
		if expr.IsThis {
			return "this"
		}
		if expr.IsSuper {
			return "base"
		}
		return expr.Name
	case *ir.Literal:
		switch expr.Kind {
		case ir.LitString:
			if strings.HasPrefix(expr.Value, "\"$") {
				return expr.Value
			}
			return fmt.Sprintf("%q", expr.Value)
		case ir.LitInt:
			return expr.Value
		case ir.LitFloat:
			return expr.Value
		case ir.LitBool:
			return expr.Value
		case ir.LitNull:
			return "null"
		default:
			return expr.Value
		}
	case *ir.BinaryExpr:
		left := generateExpr(expr.Left)
		right := generateExpr(expr.Right)
		return fmt.Sprintf("%s %s %s", left, expr.Op, right)
	case *ir.UnaryExpr:
		operand := generateExpr(expr.Operand)
		if expr.IsPrefix {
			if expr.Op == "await" {
				return "await " + operand
			}
			if expr.Op == "out" || expr.Op == "ref" {
				return expr.Op + " " + operand
			}
			return expr.Op + operand
		}
		return operand + expr.Op
	case *ir.NamedArgExpr:
		return fmt.Sprintf("%s: %s", expr.Name, generateExpr(expr.Value))
	case *ir.CallExpr:
		receiver := generateExpr(expr.Receiver)
		args := make([]string, len(expr.Args))
		for i, a := range expr.Args {
			args[i] = generateExpr(a)
		}
		argsStr := strings.Join(args, ", ")
		if expr.IsNew {
			// Array/sequence initializer: `new string[] { "a", "b" }` or
			// `new[] { "a" }` (Method is empty, type lives on the receiver).
			if len(expr.SeqInit) > 0 {
				parts := make([]string, len(expr.SeqInit))
				for i, v := range expr.SeqInit {
					parts[i] = generateExpr(v)
				}
				typeName := ""
				if ident, ok := expr.Receiver.(*ir.Ident); ok {
					typeName = ident.Name
				}
				base := strings.TrimSuffix(typeName, "[]")
				if base == "" {
					return fmt.Sprintf("new[] { %s }", strings.Join(parts, ", "))
				}
				return fmt.Sprintf("new %s[] { %s }", base, strings.Join(parts, ", "))
			}
			var receiverStr string
			if receiver != "" {
				receiverStr = receiver + "."
			}
			result := fmt.Sprintf("new %s%s(%s)", receiverStr, expr.Method, argsStr)
			if expr.Receiver != nil {
				if ident, ok := expr.Receiver.(*ir.Ident); ok {
					result = fmt.Sprintf("new %s(%s)", ident.Name, argsStr)
				}
			}
			if len(expr.ObjectInit) > 0 {
				result += " { "
				var parts []string
				for k, v := range expr.ObjectInit {
					parts = append(parts, fmt.Sprintf("%s = %s", k, generateExpr(v)))
				}
				result += strings.Join(parts, ", ")
				result += " }"
			}
			return result
		}
		var receiverStr string
		if receiver != "" {
			receiverStr = receiver + "."
		}
		var typeArgsStr string
		if len(expr.TypeArgs) > 0 {
			targs := make([]string, len(expr.TypeArgs))
			for i, ta := range expr.TypeArgs {
				targs[i] = mapTypeRefToCSharp(ta)
			}
			typeArgsStr = "<" + strings.Join(targs, ", ") + ">"
		}
		return fmt.Sprintf("%s%s%s(%s)", receiverStr, expr.Method, typeArgsStr, argsStr)
	case *ir.RemovedExpr:
		return "null"
	case *ir.MemberExpr:
		receiver := generateExpr(expr.Receiver)
		if expr.IsAlias {
			return fmt.Sprintf("%s::%s", receiver, expr.Member)
		}
		// Xamarin.Forms.Maps.Pin.Position → MAUI Pin.Location. The IR has no
		// static type info, so instance access is recognized by the
		// conventional receiver name (`pin`, `mapPin`, ...). The mapping pass
		// already remaps the general case; this handles residual instance
		// accesses whose receiver chain did not resolve to a table key.
		if expr.Member == "Position" {
			if ident, ok := expr.Receiver.(*ir.Ident); ok &&
				ident.Name != "Pin" &&
				strings.HasSuffix(strings.ToLower(ident.Name), "pin") {
				expr.Member = "Location"
			}
		}
		if expr.IsOptional && receiver != "" {
			return fmt.Sprintf("%s?.%s", receiver, expr.Member)
		}
		if receiver != "" {
			return fmt.Sprintf("%s.%s", receiver, expr.Member)
		}
		return expr.Member
	case *ir.IndexExpr:
		receiver := generateExpr(expr.Receiver)
		index := generateExpr(expr.Index)
		if expr.IsOptional {
			return fmt.Sprintf("%s?[%s]", receiver, index)
		}
		return fmt.Sprintf("%s[%s]", receiver, index)
	case *ir.ConditionalExpr:
		cond := generateExpr(expr.Condition)
		trueBranch := generateExpr(expr.TrueBranch)
		falseBranch := generateExpr(expr.FalseBranch)
		return fmt.Sprintf("%s ? %s : %s", cond, trueBranch, falseBranch)
	case *ir.TypeCastExpr:
		targetType := mapTypeRefToCSharp(expr.TargetType)
		inner := generateExpr(expr.Expr)
		if expr.IsSafe {
			return fmt.Sprintf("%s as %s", inner, targetType)
		}
		if _, ok := expr.Expr.(*ir.BinaryExpr); ok {
			return fmt.Sprintf("(%s)(%s)", targetType, inner)
		}
		return fmt.Sprintf("(%s)%s", targetType, inner)
	case *ir.IsExpr:
		targetType := mapTypeRefToCSharp(expr.TargetType)
		inner := generateExpr(expr.Expr)
		if expr.IsNegated {
			if expr.VarName != "" {
				return fmt.Sprintf("%s is not %s %s", inner, targetType, expr.VarName)
			}
			if expr.TargetType != nil && expr.TargetType.RawName == "null" {
				return fmt.Sprintf("%s is not null", inner)
			}
			return fmt.Sprintf("%s is not %s", inner, targetType)
		}
		if expr.VarName != "" {
			return fmt.Sprintf("%s is %s %s", inner, targetType, expr.VarName)
		}
		return fmt.Sprintf("%s is %s", inner, targetType)
	case *ir.LambdaExpr:
		params := make([]string, len(expr.Params))
		for i, p := range expr.Params {
			if p.Type != nil && p.Type.RawName != "Any" {
				params[i] = fmt.Sprintf("%s %s", mapTypeRefToCSharp(p.Type), p.Name)
			} else {
				params[i] = p.Name
			}
		}
		prefix := ""
		if expr.IsAsync {
			prefix = "async "
		}
		var paramStr string
		if len(params) == 1 {
			paramStr = params[0]
		} else {
			paramStr = "(" + strings.Join(params, ", ") + ")"
		}
		if expr.IsShort && expr.Body != nil && len(expr.Body.Stmts) == 1 {
			if ret, ok := expr.Body.Stmts[0].(*ir.ReturnStmt); ok && ret.Value != nil {
				return fmt.Sprintf("%s%s => %s", prefix, paramStr, generateExpr(ret.Value))
			}
			if es, ok := expr.Body.Stmts[0].(*ir.ExprStmt); ok {
				return fmt.Sprintf("%s%s => %s", prefix, paramStr, generateExpr(es.Expr))
			}
		}
		body := ""
		if expr.Body != nil {
			body, _ = generateStmtBody(expr.Body, 0)
		}
		body = strings.TrimSpace(body)
		if expr.IsShort {
			return fmt.Sprintf("%s(%s) => %s", prefix, strings.Join(params, ", "), body)
		}
		if prefix != "" {
			return fmt.Sprintf("%s(%s) => { %s }", prefix, strings.Join(params, ", "), body)
		}
		return fmt.Sprintf("(%s) => { %s }", strings.Join(params, ", "), body)
	case *ir.SwitchExpr:
		var parts []string
		input := generateExpr(expr.Value)
		for _, c := range expr.Cases {
			if c.IsDefault {
				for _, stmt := range c.Body.Stmts {
					if ret, ok := stmt.(*ir.ReturnStmt); ok && ret.Value != nil {
						parts = append(parts, fmt.Sprintf("_ => %s", generateExpr(ret.Value)))
					}
				}
			} else {
				for _, v := range c.Values {
					for _, stmt := range c.Body.Stmts {
						if ret, ok := stmt.(*ir.ReturnStmt); ok && ret.Value != nil {
							parts = append(parts, fmt.Sprintf("%s => %s", generateExpr(v), generateExpr(ret.Value)))
						}
					}
				}
			}
		}
		return fmt.Sprintf("%s switch { %s }", input, strings.Join(parts, ", "))
	case *ir.TupleExpr:
		var parts []string
		for _, e := range expr.Elements {
			parts = append(parts, generateExpr(e))
		}
		return fmt.Sprintf("(%s)", strings.Join(parts, ", "))
	case *ir.CollectionInitExpr:
		var parts []string
		for _, e := range expr.Elements {
			parts = append(parts, generateExpr(e))
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	case *ir.QueryExpr:
		parts := []string{fmt.Sprintf("from %s in %s", expr.VarName, generateExpr(expr.Source))}
		if expr.Where != nil {
			parts = append(parts, fmt.Sprintf("where %s", generateExpr(expr.Where)))
		}
		if len(expr.OrderBy) > 0 {
			var ob []string
			for _, k := range expr.OrderBy {
				s := generateExpr(k.Key)
				if k.Descending {
					s += " descending"
				}
				ob = append(ob, s)
			}
			parts = append(parts, "orderby "+strings.Join(ob, ", "))
		}
		if expr.Select != nil {
			parts = append(parts, fmt.Sprintf("select %s", generateExpr(expr.Select)))
		}
		// Parenthesized so trailing method calls (.ToList(), .Sum()) bind to
		// the whole query, not just the select projection.
		return "(" + strings.Join(parts, " ") + ")"
	default:
		return fmt.Sprintf("%v", expr)
	}
}

func (g *MAUIGenerator) GenerateFromCodeIR(codeIR *ir.CodeIR, manifestIR *ir.IR) ([]generator.GeneratedFile, error) {
	var files []generator.GeneratedFile

	appName := "Todo"
	if manifestIR != nil && manifestIR.Meta.AppName != "" {
		appName = manifestIR.Meta.AppName
	} else {
		for _, td := range codeIR.TypeIndex {
			if strings.Contains(strings.ToLower(td.Name), "app") &&
				(td.Superclass == "Application" || strings.Contains(td.Superclass, "Application")) {
				appName = td.Name
				break
			}
		}
	}
	appNamePascal := generator.ToPascalCase(appName)

	usesNewtonsoft, usesAzure, usesAzureSQLite, usesMaps := scanProjectDependencies(codeIR.TypeIndex)
	usesGeocoder := false
	usesCarouselPage := false
	for _, td := range codeIR.TypeIndex {
		markAsyncLambdas(td)
		if typeUsesBareName(td, "Geocoder") {
			usesGeocoder = true
		}
		if strings.HasSuffix(strings.ToLower(td.Superclass), "carouselpage") {
			usesCarouselPage = true
		}
	}
	projectFiles := g.generateProjectFile(appNamePascal, appName, usesNewtonsoft, usesAzure, usesAzureSQLite, usesMaps, usesGeocoder, usesCarouselPage)
	files = append(files, projectFiles...)

	var xamlItemLines []string
	for rel := range codeIR.PageXAML {
		rel = strings.ReplaceAll(rel, "/", "\\")
		xamlItemLines = append(xamlItemLines, fmt.Sprintf(`    <MauiXaml Include="%s" />`, rel))
	}
	sort.Strings(xamlItemLines)
	itemSet := strings.Join(xamlItemLines, "\n")
	for i, pf := range files {
		if strings.HasSuffix(pf.Path, ".csproj") {
			files[i].Content = strings.Replace(pf.Content, "__MAUI_XAML_ITEMS__", itemSet, 1)
			break
		}
	}

	appXaml := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8" ?>
<Application xmlns="http://schemas.microsoft.com/dotnet/2021/maui"
             xmlns:x="http://schemas.microsoft.com/winfx/2009/xaml"
             x:Class="%s.App">
    <Application.Resources>
        <ResourceDictionary>
            <Color x:Key="primary">%s</Color>
            <Color x:Key="primaryDark">#6FA22E</Color>
        </ResourceDictionary>
    </Application.Resources>
</Application>`, appNamePascal, primaryColor(manifestIR))

	files = append(files, generator.GeneratedFile{
		Path:    filepath.Join("Platforms", "MAUI", "App.xaml"),
		Content: appXaml,
	})

	files = append(files, generateAppShellFiles(appNamePascal)...)

	files = append(files, g.generatePlatformFiles(appNamePascal)...)

	sortedTypes := make([]*ir.TypeDecl, 0, len(codeIR.TypeIndex))
	for _, td := range codeIR.TypeIndex {
		sortedTypes = append(sortedTypes, td)
	}
	sort.Slice(sortedTypes, func(i, j int) bool {
		return sortedTypes[i].FullName() < sortedTypes[j].FullName()
	})

	for _, td := range sortedTypes {
		cat := classifyType(td)
		path := cSharpFilePath(td, cat)
		content, err := generateCSharpForType(td, path)
		if err != nil {
			return nil, err
		}
		if content != nil {
			files = append(files, *content)
		}
	}

	relPaths := make([]string, 0, len(codeIR.PageXAML))
	for rel := range codeIR.PageXAML {
		relPaths = append(relPaths, rel)
	}
	sort.Strings(relPaths)
	for _, rel := range relPaths {
		files = append(files, generator.GeneratedFile{
			Path:    filepath.ToSlash(rel),
			Content: codeIR.PageXAML[rel],
		})
	}

	return files, nil
}

// markAsyncLambdas walks a type's methods and marks any lambda expression
// whose body contains an `await` as IsAsync, so the generator can emit the
// `async` modifier (required by C# for lambdas using await).
func markAsyncLambdas(td *ir.TypeDecl) {
	for _, md := range td.Methods {
		if md.Body == nil {
			continue
		}
		markAsyncLambdasInStmt(md.Body)
	}
}

func markAsyncLambdasInStmt(s ir.Stmt) bool {
	switch x := s.(type) {
	case *ir.BlockStmt:
		for _, sub := range x.Stmts {
			if markAsyncLambdasInStmt(sub) {
				return true
			}
		}
	case *ir.IfStmt:
		if markAsyncLambdasInExpr(x.Cond) {
			markAsyncLambdasInBlock(x.Then)
			markAsyncLambdasInBlock(x.Else)
		}
	case *ir.ReturnStmt:
		return markAsyncLambdasInExpr(x.Value)
	case *ir.AssignStmt:
		return markAsyncLambdasInExpr(x.Target) || markAsyncLambdasInExpr(x.Value)
	case *ir.ExprStmt:
		return markAsyncLambdasInExpr(x.Expr)
	case *ir.VarDeclStmt:
		return markAsyncLambdasInExpr(x.Value)
	case *ir.ForEachStmt:
		return markAsyncLambdasInExpr(x.Iterable) || markAsyncLambdasInBlock(x.Body)
	case *ir.ForStmt:
		if x.Init != nil {
			markAsyncLambdasInStmt(x.Init)
		}
		return markAsyncLambdasInExpr(x.Cond) || (x.Post != nil && markAsyncLambdasInStmt(x.Post)) || markAsyncLambdasInBlock(x.Body)
	}
	return false
}

func markAsyncLambdasInBlock(b *ir.BlockStmt) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Stmts {
		if markAsyncLambdasInStmt(s) {
			return true
		}
	}
	return false
}

func markAsyncLambdasInExpr(e ir.Expr) bool {
	if e == nil {
		return false
	}
	switch x := e.(type) {
	case *ir.UnaryExpr:
		if x.Op == "await" {
			return true
		}
		return markAsyncLambdasInExpr(x.Operand)
	case *ir.CallExpr:
		markAsyncLambdasInExpr(x.Receiver)
		for _, a := range x.Args {
			markAsyncLambdasInExpr(a)
		}
		for _, a := range x.SeqInit {
			markAsyncLambdasInExpr(a)
		}
		for _, v := range x.ObjectInit {
			markAsyncLambdasInExpr(v)
		}
		if exprMeth := x.Method; exprMeth != "" && (exprMeth == "await" || exprMeth == "__await") {
			return true
		}
		return false
	case *ir.MemberExpr:
		return markAsyncLambdasInExpr(x.Receiver)
	case *ir.BinaryExpr:
		return markAsyncLambdasInExpr(x.Left) || markAsyncLambdasInExpr(x.Right)
	case *ir.LambdaExpr:
		if containsAwait(x.Body) {
			x.IsAsync = true
		}
		return false
	case *ir.ConditionalExpr:
		return markAsyncLambdasInExpr(x.Condition) || markAsyncLambdasInExpr(x.TrueBranch) || markAsyncLambdasInExpr(x.FalseBranch)
	}
	return false
}

func containsAwait(b *ir.BlockStmt) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Stmts {
		if markAsyncLambdasInStmt(s) {
			return true
		}
	}
	return false
}

func primaryColor(irData *ir.IR) string {
	if irData != nil && irData.Meta.PrimaryColor != "" {
		return irData.Meta.PrimaryColor
	}
	return "#91CA47"
}

func androidManifest(appName string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/2009/android"
          android:versionCode="1"
          android:versionName="1.0"
          android:installLocation="auto"
          package="%s">
  <application android:allowBackup="true"
               android:label="%s"
               android:icon="@mipmap/appicon"
               android:theme="@style/Maui.SplashTheme">
  </application>
  <uses-sdk android:minSdkVersion="21"
            android:targetSdkVersion="34" />
</manifest>
`, strings.ToLower(appName), appName)
}

func androidMainActivity(appName string) string {
	return fmt.Sprintf(`using Android.App;
using Android.Content.PM;
using Android.OS;
using Microsoft.Maui;
using Microsoft.Maui.Controls;

namespace %s;

[Activity(Theme = "@style/Maui.SplashTheme",
    MainLauncher = true,
    ConfigurationChanges = ConfigChanges.ScreenSize | ConfigChanges.Orientation | ConfigChanges.UiMode | ConfigChanges.ScreenLayout | ConfigChanges.SmallestScreenSize,
    Icon = "@mipmap/appicon")]
public class MainActivity : MauiAppCompatActivity
{
}
`, appName)
}

func iOSAppDelegate(appName string) string {
	return fmt.Sprintf(`using Foundation;
using UIKit;
using Microsoft.Maui;

namespace %s;

[Register("AppDelegate")]
public class AppDelegate : MauiUIApplicationDelegate
{
    protected override MauiApp CreateMauiApp() => MauiProgram.CreateMauiApp();
}
`, appName)
}

func macOSAppDelegate(appName string) string {
	return fmt.Sprintf(`using Foundation;
using AppKit;
using Microsoft.Maui;

namespace %s;

[Register("AppDelegate")]
public class AppDelegate : MauiUIApplicationDelegate
{
    public override bool Application(NSApplicationDelegate args, NSNotification notification)
    {
        return base.Application(args, notification);
    }

    protected override MauiApp CreateMauiApp() => MauiProgram.CreateMauiApp();
}
`, appName)
}

func windowsAppXaml(appName string) string {
	return fmt.Sprintf(`<Application
            x:Class="MainWindow"
            xmlns="http://schemas.microsoft.com/winfx/2006/xaml/presentation"
            xmlns:x="http://schemas.microsoft.com/winfx/2006/xaml"
            xmlns:toolkit="http://schemas.microsoft.com/dotnet/2022/maui/toolkit"
            xmlns:local="using:%s">
    <Application.Resources>
        <ResourceDictionary>
        </ResourceDictionary>
    </Application.Resources>
</Application>
`, appName)
}

func windowsAppCs(appName string) string {
	return fmt.Sprintf(`using Microsoft.UI;
using Microsoft.UI.Xaml;
using Microsoft.Maui;
using Microsoft.Maui.Controls;
using Microsoft.Maui.Controls.Platform;

namespace %s;

public partial class App : Application
{
    public App()
    {
        InitializeComponent();
    }

    protected override Window CreateWindow(IActivationState activationState)
    {
        return new Window(new AppShell());
    }
}
`, appName)
}

func resourcesString() string {
	return `<resources xmlns:tools="http://schemas.android.com/tools">
    <string name="app_name">Todo</string>
    <string name="appbar_menu">Menu</string>
</resources>`
}

