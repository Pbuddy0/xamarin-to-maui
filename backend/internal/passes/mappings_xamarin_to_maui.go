package passes

// xamarinToMauiMappings maps Xamarin.Forms APIs to .NET MAUI equivalents.
// This is the core of the source-to-source migration: every API reference
// in the source CodeIR is rewritten using these tables.
//
// Conversion types:
//   "direct"     — 1:1 API rename, e.g. Xamarin.Forms.Label → Microsoft.Maui.Controls.Label
//   "wrapper"    — API shape changed, needs a wrapper method, e.g. DisplayAlert → DisplayAlertAsync
//   "manual"     — semantic change, developer must review and adjust
//   "unsupported"— no equivalent, must be rewritten
//
// Confidence reflects how reliably the conversion can be automated:
//   0.95 = always safe, 0.90-0.94 = usually safe, 0.80-0.89 = may need review, <0.80 = high risk

var xamarinToMauiMappings = map[string]APIMapping{
	// --- Layout containers ---
	"Xamarin.Forms.StackLayout":          {TargetAPI: "Microsoft.Maui.Controls.StackLayout", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Grid":               {TargetAPI: "Microsoft.Maui.Controls.Grid", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.AbsoluteLayout":      {TargetAPI: "Microsoft.Maui.Controls.AbsoluteLayout", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.RelativeLayout":      {TargetAPI: "Microsoft.Maui.Controls.RelativeLayout", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Frame":               {TargetAPI: "Microsoft.Maui.Controls.Border", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Forms.ScrollView":          {TargetAPI: "Microsoft.Maui.Controls.ScrollView", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.PancakeView":         {TargetAPI: "Microsoft.Maui.Controls.Border", ConversionType: "wrapper", Confidence: 0.75},
	"Xamarin.Forms.ContentView":         {TargetAPI: "Microsoft.Maui.Controls.ContentView", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.BoxView":             {TargetAPI: "Microsoft.Maui.Controls.BoxView", ConversionType: "direct", Confidence: 0.99},

	// --- Input controls ---
	"Xamarin.Forms.Entry":               {TargetAPI: "Microsoft.Maui.Controls.Entry", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Editor":              {TargetAPI: "Microsoft.Maui.Controls.Editor", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Button":              {TargetAPI: "Microsoft.Maui.Controls.Button", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Label":               {TargetAPI: "Microsoft.Maui.Controls.Label", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Switch":              {TargetAPI: "Microsoft.Maui.Controls.Switch", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.CheckBox":            {TargetAPI: "Microsoft.Maui.Controls.CheckBox", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Slider":              {TargetAPI: "Microsoft.Maui.Controls.Slider", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Entry.Completed":     {TargetAPI: "Microsoft.Maui.Controls.Entry.Completed", ConversionType: "direct", Confidence: 0.90},
	"Xamarin.Forms.Picker":              {TargetAPI: "Microsoft.Maui.Controls.Picker", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.DatePicker":          {TargetAPI: "Microsoft.Maui.Controls.DatePicker", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.TimePicker":          {TargetAPI: "Microsoft.Maui.Controls.TimePicker", ConversionType: "direct", Confidence: 0.99},

	// --- List & data-bound controls ---
	"Xamarin.Forms.ListView":            {TargetAPI: "Microsoft.Maui.Controls.CollectionView", ConversionType: "wrapper", Confidence: 0.80},
	"Xamarin.Forms.DataTemplate":        {TargetAPI: "Microsoft.Maui.Controls.DataTemplate", ConversionType: "direct", Confidence: 0.90},
	"Xamarin.Forms.ViewCell":            {TargetAPI: "Microsoft.Maui.Controls.ViewCell", Confidence: 0.75, ConversionType: "wrapper"},
	"Xamarin.Forms.DataTemplateSelector": {TargetAPI: "Microsoft.Maui.Controls.DataTemplateSelector", ConversionType: "direct", Confidence: 0.90},

	// --- Navigation ---
	"Xamarin.Forms.NavigationPage":      {TargetAPI: "Microsoft.Maui.Controls.NavigationPage", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.TabbedPage":          {TargetAPI: "Microsoft.Maui.Controls.TabbedPage", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.MasterDetailPage":    {TargetAPI: "Microsoft.Maui.Controls.FlyoutPage", ConversionType: "wrapper", Confidence: 0.85},
	// FlyoutPage.Flyout replaces the Xamarin.Forms.MasterDetailPage.Master
	// property (Detail is replaced by FlyoutPage.Detail). The chain-remap
	// matches the bare member name against a `this.` receiver and re-attaches
	// the remapped member, so this entry handles both instance and static refs.
	"Xamarin.Forms.MasterDetailPage.Master": {TargetAPI: "Microsoft.Maui.Controls.FlyoutPage.Flyout", ConversionType: "wrapper", Confidence: 0.80},
	"Xamarin.Forms.CarouselPage":        {TargetAPI: "Microsoft.Maui.Controls.CarouselPage", ConversionType: "direct", Confidence: 0.95},

	// --- Maps (net10 removed Position/Geocoder; compat shims emitted by the
	// generator for CarouselPage and Geocoder) ---
	"Xamarin.Forms.Maps.Position":  {TargetAPI: "Microsoft.Maui.Devices.Sensors.Location", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Forms.Maps.Geocoder":  {TargetAPI: "Microsoft.Maui.Devices.Sensors.Geocoder", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Forms.Maps.MapSpan":   {TargetAPI: "Microsoft.Maui.Maps.MapSpan", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.Maps.Distance":  {TargetAPI: "Microsoft.Maui.Maps.Distance", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.Maps.Pin.Position": {TargetAPI: "Microsoft.Maui.Controls.Maps.Pin.Location", ConversionType: "wrapper", Confidence: 0.85},

	// --- Property-changing notifications (moved from Xamarin.Forms to BCL) ---
	"Xamarin.Forms.PropertyChangingEventHandler": {TargetAPI: "System.ComponentModel.PropertyChangingEventHandler", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.PropertyChangingEventArgs":    {TargetAPI: "System.ComponentModel.PropertyChangingEventArgs", ConversionType: "direct", Confidence: 0.99},

	// --- Images ---
	"Xamarin.Forms.Image":               {TargetAPI: "Microsoft.Maui.Controls.Image", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.ImageView":           {TargetAPI: "Microsoft.Maui.Controls.Image", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.CachedImage":         {TargetAPI: "Microsoft.Maui.Controls.Image", ConversionType: "wrapper", Confidence: 0.70},

	// --- Layout options ---
	"Xamarin.Forms.LayoutOptions":       {TargetAPI: "Microsoft.Maui.Controls.LayoutOptions", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.LayoutOptions.Start": {TargetAPI: "Microsoft.Maui.Controls.LayoutOptions.Start", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.LayoutOptions.FillAndExpand": {TargetAPI: "Microsoft.Maui.Controls.LayoutOptions.FillAndExpand", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.HorizontalOptions":   {TargetAPI: "Microsoft.Maui.Controls.HorizontalOptions", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.VerticalOptions":     {TargetAPI: "Microsoft.Maui.Controls.VerticalOptions", ConversionType: "direct", Confidence: 0.99},

	// --- Device & platform ---
	"Xamarin.Forms.Device":              {TargetAPI: "Microsoft.Maui.Controls.Device", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.Device.BeginInvokeOnMainThread": {TargetAPI: "Microsoft.Maui.Controls.MainThread.BeginInvokeOnMainThread", ConversionType: "wrapper", Confidence: 0.95},
	"Xamarin.Forms.Device.OpenUri":      {TargetAPI: "Microsoft.Maui.ApplicationModel.OpenUriAsync", ConversionType: "wrapper", Confidence: 0.90},
	"Xamarin.Forms.Device.OnPlatform":   {TargetAPI: "Microsoft.Maui.Controls.OnPlatform", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.OnPlatform":          {TargetAPI: "Microsoft.Maui.Controls.OnPlatform", ConversionType: "direct", Confidence: 0.99},

	// --- Colors ---
	"Xamarin.Forms.Color":               {TargetAPI: "Microsoft.Maui.Graphics.Color", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.Color.FromHex":       {TargetAPI: "Microsoft.Maui.Graphics.Color.FromArgb", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Forms.Color.Transparent":   {TargetAPI: "Microsoft.Maui.Graphics.Colors.Transparent", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Color.White":         {TargetAPI: "Microsoft.Maui.Graphics.Colors.White", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Color.Black":         {TargetAPI: "Microsoft.Maui.Graphics.Colors.Black", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Color.Red":           {TargetAPI: "Microsoft.Maui.Graphics.Colors.Red", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Color.Green":         {TargetAPI: "Microsoft.Maui.Graphics.Colors.Green", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Color.Blue":          {TargetAPI: "Microsoft.Maui.Graphics.Colors.Blue", ConversionType: "direct", Confidence: 0.99},

	// --- Text & fonts ---
	"Xamarin.Forms.NamedSize":           {TargetAPI: "Microsoft.Maui.Controls.NamedSize", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.NamedSize.Large":     {TargetAPI: "Microsoft.Maui.Controls.NamedSize.Large", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.NamedSize.Medium":    {TargetAPI: "Microsoft.Maui.Controls.NamedSize.Medium", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.NamedSize.Small":     {TargetAPI: "Microsoft.Maui.Controls.NamedSize.Small", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.FontSize":            {TargetAPI: "Microsoft.Maui.Controls.FontSize", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.FontAttribute":       {TargetAPI: "Microsoft.Maui.Controls.FontAttributes", ConversionType: "wrapper", Confidence: 0.80},
	"Xamarin.Forms.TextAlignment":       {TargetAPI: "Microsoft.Maui.Controls.TextAlignment", ConversionType: "direct", Confidence: 0.99},

	// --- Resources & dictionaries ---
	"Xamarin.Forms.ResourceDictionary":    {TargetAPI: "Microsoft.Maui.Controls.ResourceDictionary", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Application.Current": {TargetAPI: "Microsoft.Maui.Controls.Application.Current", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Application.Resources": {TargetAPI: "Microsoft.Maui.Controls.Application.Current.Resources", ConversionType: "wrapper", Confidence: 0.80},

	// --- Dependency service ---
	"Xamarin.Forms.DependencyService":   {TargetAPI: "Microsoft.Maui.Controls.DependencyService", ConversionType: "direct", Confidence: 0.90},
	"Xamarin.Forms.IDependencyService":  {TargetAPI: "Microsoft.Maui.Controls.IDependencyService", ConversionType: "direct", Confidence: 0.90},
	"Xamarin.Forms.Dependency":          {TargetAPI: "Microsoft.Maui.Controls.DependencyAttribute", ConversionType: "wrapper", Confidence: 0.85},

	// --- MVVM ---
	"Xamarin.Forms.INotifyPropertyChanged": {TargetAPI: "System.ComponentModel.INotifyPropertyChanged", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.BindableObject":      {TargetAPI: "Microsoft.Maui.Controls.BindableObject", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.BindableProperty":    {TargetAPI: "Microsoft.Maui.Controls.BindableProperty", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Binding":             {TargetAPI: "Microsoft.Maui.Controls.Binding", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.BindingMode":         {TargetAPI: "Microsoft.Maui.Controls.BindingMode", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.BindingContext":      {TargetAPI: "Microsoft.Maui.Controls.Element.BindingContext", ConversionType: "direct", Confidence: 0.85},

	// --- Base classes ---
	"Xamarin.Forms.Page":                {TargetAPI: "Microsoft.Maui.Controls.Page", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.ContentPage":       {TargetAPI: "Microsoft.Maui.Controls.ContentPage", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.Application":       {TargetAPI: "Microsoft.Maui.Controls.Application", ConversionType: "direct", Confidence: 0.99},

	// --- File/media ---
	"Xamarin.Forms.FileImageSource":     {TargetAPI: "Microsoft.Maui.Controls.FileImageSource", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.ImageSource":         {TargetAPI: "Microsoft.Maui.Controls.ImageSource", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.UriImageSource":      {TargetAPI: "Microsoft.Maui.Controls.UriImageSource", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.DeviceDisplay":       {TargetAPI: "Microsoft.Maui.Devices.IDisplayInfo", ConversionType: "wrapper", Confidence: 0.70},

	// --- Display/alert dialogs ---
	"Xamarin.Forms.Page.DisplayAlert":   {TargetAPI: "Microsoft.Maui.Controls.Page.DisplayAlert", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.Page.DisplayActionSheet": {TargetAPI: "Microsoft.Maui.Controls.Page.DisplayActionSheet", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.Page.ActionSheet":    {TargetAPI: "Microsoft.Maui.Controls.Page.DisplayActionSheet", ConversionType: "wrapper", Confidence: 0.85},

	// --- Members removed in .NET MAUI (no API equivalent). The ObjectInit key
	// remap drops these assignments; the MemberExpr/CallExpr paths neutralize
	// them so code referencing them still compiles.
	"Xamarin.Forms.Page.IconProperty":    {TargetAPI: "(removed)", ConversionType: "unsupported", Confidence: 0.95},
	"Xamarin.Forms.Page.Icon":            {TargetAPI: "(removed)", ConversionType: "unsupported", Confidence: 0.95},
	"Xamarin.Forms.ToolbarItem.Icon":     {TargetAPI: "(removed)", ConversionType: "unsupported", Confidence: 0.90},
	"Xamarin.Forms.ToolbarItem.Name":     {TargetAPI: "(removed)", ConversionType: "unsupported", Confidence: 0.90},
	"Xamarin.Forms.ToolbarItem.IconProperty": {TargetAPI: "(removed)", ConversionType: "unsupported", Confidence: 0.90},

	// --- Gestures ---
	"Xamarin.Forms.TapGestureRecognizer":  {TargetAPI: "Microsoft.Maui.Controls.TapGestureRecognizer", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.PinchGestureRecognizer": {TargetAPI: "Microsoft.Maui.Controls.PinchGestureRecognizer", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Forms.LongPressGestureRecognizer": {TargetAPI: "Microsoft.Maui.Controls.LongPressGestureRecognizer", Confidence: 0.70, ConversionType: "wrapper"},

	// --- Animation ---
	"Xamarin.Forms.ViewExtensions":      {TargetAPI: "Microsoft.Maui.Controls.ViewExtensions", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.Animate":             {TargetAPI: "Microsoft.Maui.Controls.ViewExtensions.Animate", ConversionType: "direct", Confidence: 0.90},

	// --- Essential package (device features) ---
	"Xamarin.Essentials":                {TargetAPI: "Microsoft.Maui.ApplicationModel", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Essentials.DeviceInfo":     {TargetAPI: "Microsoft.Maui.Devices.DeviceInfo", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Essentials.DeviceDisplay":  {TargetAPI: "Microsoft.Maui.Devices.IDisplayInfo", ConversionType: "wrapper", Confidence: 0.80},
	"Xamarin.Essentials.Geolocation":    {TargetAPI: "Microsoft.Maui.Devices.Geolocation", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Essentials.Geolocation.GetLocationAsync": {TargetAPI: "Microsoft.Maui.Devices.Geolocation.GetLocationAsync", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Essentials.Geolocation.GetLastLocationAsync": {TargetAPI: "Microsoft.Maui.Devices.Geolocation.GetLastLocationAsync", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Essentials.Preferences":    {TargetAPI: "Microsoft.Maui.Storage.Preferences", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Essentials.Preferences.Get": {TargetAPI: "Microsoft.Maui.Storage.Preferences.Get", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Essentials.Preferences.Set": {TargetAPI: "Microsoft.Maui.Storage.Preferences.Set", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Essentials.Clipboard":      {TargetAPI: "Microsoft.Maui.Controls.Clipboard", ConversionType: "wrapper", Confidence: 0.80},
	"Xamarin.Essentials.Clipboard.SetTextAsync": {TargetAPI: "Microsoft.Maui.Controls.Clipboard.Default.SetTextAsync", ConversionType: "wrapper", Confidence: 0.80},
	"Xamarin.Essentials.Connectivity": {TargetAPI: "Microsoft.Maui.Networking.Connectivity", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Essentials.Connectivity.ConnectivityChanged": {TargetAPI: "Microsoft.Maui.Networking.Connectivity.ConnectivityChanged", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Essentials.Battery":        {TargetAPI: "Microsoft.Maui.Devices.Battery", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Essentials.Battery.GetEnergySaverStatus": {TargetAPI: "Microsoft.Maui.Devices.Battery.EnergySaverStatus", ConversionType: "wrapper", Confidence: 0.80},
	"Xamarin.Essentials.Orientation":    {TargetAPI: "Microsoft.Maui.Devices.DisplayOrientation", ConversionType: "wrapper", Confidence: 0.70},
	"Xamarin.Essentials.ScreenSize":     {TargetAPI: "Microsoft.Maui.Devices.DisplayDensity", ConversionType: "wrapper", Confidence: 0.60},
	"Xamarin.Essentials.SecureStorage":  {TargetAPI: "Microsoft.Maui.Storage.SecureStorage", ConversionType: "wrapper", Confidence: 0.90},
	"Xamarin.Essentials.SecureStorage.SetAsync": {TargetAPI: "Microsoft.Maui.Storage.SecureStorage.SetAsync", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Essentials.SecureStorage.GetAsync": {TargetAPI: "Microsoft.Maui.Storage.SecureStorage.GetAsync", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Essentials.FileSystem":     {TargetAPI: "Microsoft.Maui.Storage.FileSystem", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Essentials.FileSystem.AppDataDirectory": {TargetAPI: "Microsoft.Maui.Storage.FileSystem.AppDataDirectory", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Essentials.Share":          {TargetAPI: "Microsoft.Maui.ApplicationModel.DataTransfer.Share", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Essentials.Share.RequestAsync": {TargetAPI: "Microsoft.Maui.ApplicationModel.DataTransfer.Share.RequestAsync", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Essentials.Email":          {TargetAPI: "Microsoft.Maui.ApplicationModel.Communication.Email", Confidence: 0.75, ConversionType: "wrapper"},
	"Xamarin.Essentials.Launcher":       {TargetAPI: "Microsoft.Maui.ApplicationModel.Launcher", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Essentials.Launcher.OpenAsync": {TargetAPI: "Microsoft.Maui.ApplicationModel.Launcher.OpenAsync", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Essentials.PhoneDialer":    {TargetAPI: "Microsoft.Maui.ApplicationModel.PhonePhoneCall.PhoneCallManager", ConversionType: "wrapper", Confidence: 0.70},
	"Xamarin.Essentials.TextToSpeech":   {TargetAPI: "Microsoft.Maui.ApplicationModel.TextToSpeech.TextToSpeech", ConversionType: "wrapper", Confidence: 0.75},
	"Xamarin.Essentials.Vibration":      {TargetAPI: "Microsoft.Maui.Devices.Vibration", ConversionType: "wrapper", Confidence: 0.80},
	"Xamarin.Essentials.Gyroscope":      {TargetAPI: "Microsoft.Maui.Devices.Sensor.Gyroscope", ConversionType: "wrapper", Confidence: 0.70},
	"Xamarin.Essentials.Accelerometer":  {TargetAPI: "Microsoft.Maui.Devices.Sensor.Accelerometer", ConversionType: "wrapper", Confidence: 0.70},

	// --- Navigation ---
	"Xamarin.Essentials.AppInfo":        {TargetAPI: "Microsoft.Maui.ApplicationModel.AppInfo", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Essentials.AppInfo.PackageName": {TargetAPI: "Microsoft.Maui.ApplicationModel.AppInfo.PackageName", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Essentials.AppInfo.VersionString": {TargetAPI: "Microsoft.Maui.ApplicationModel.AppInfo.VersionString", ConversionType: "direct", Confidence: 0.99},
	"Xamarin.Essentials.SecureStorage.Default": {TargetAPI: "Microsoft.Maui.Storage.SecureStorage.Default", ConversionType: "direct", Confidence: 0.90},

	// --- SQLite ---
	"SQLite.SQLiteAsyncConnection":      {TargetAPI: "Microsoft.Data.Sqlite.SqliteConnection", ConversionType: "manual", Confidence: 0.70},
	"SQLite.SQLiteTable":                {TargetAPI: "Microsoft.Data.Sqlite.SqliteCommand", Confidence: 0.50, ConversionType: "manual"},
	"SQLite.SQLiteOpenFlags":            {TargetAPI: "Microsoft.Data.Sqlite.SqliteOpenMode", Confidence: 0.50, ConversionType: "manual"},
	"SQLite.SQLiteOpenFlags.ReadWrite":  {TargetAPI: "Microsoft.Data.Sqlite.SqliteOpenMode.ReadWriteCreate", Confidence: 0.50, ConversionType: "manual"},
	"SQLite.SQLiteOpenFlags.Create":     {TargetAPI: "", Confidence: 0.30, ConversionType: "unsupported"},
	"SQLite.SQLiteOpenFlags.SharedCache": {TargetAPI: "", Confidence: 0.30, ConversionType: "unsupported"},
	"SQLite.SQLiteConnection":           {TargetAPI: "Microsoft.Data.Sqlite.SqliteConnection", Confidence: 0.60, ConversionType: "wrapper"},
	"SQLite.Table":                      {TargetAPI: "Microsoft.Data.Sqlite.SqliteCommand", Confidence: 0.40, ConversionType: "manual"},
	"SQLite.CreateTableAsync":           {TargetAPI: "System.ComponentModel.DataAnnotations.Schema.TableAttribute", Confidence: 0.30, ConversionType: "manual"},
	"SQLite.PrimaryKey":                 {TargetAPI: "System.ComponentModel.DataAnnotations.KeyAttribute", ConversionType: "wrapper", Confidence: 0.70},
	"SQLite.AutoIncrement":              {TargetAPI: "System.ComponentModel.DataAnnotations.KeyAttribute", Confidence: 0.60, ConversionType: "wrapper"},
	"SQLite.Column":                     {TargetAPI: "System.ComponentModel.DataAnnotations.ColumnAttribute", ConversionType: "wrapper", Confidence: 0.70},
	"SQLite.NotNull":                    {TargetAPI: "System.ComponentModel.DataAnnotations.RequiredAttribute", ConversionType: "wrapper", Confidence: 0.70},
	"SQLite.Unique":                     {TargetAPI: "System.ComponentModel.DataAnnotations.UniqueAttribute", Confidence: 0.40, ConversionType: "manual"},
	"SQLite.Ignore":                     {TargetAPI: "System.ComponentModel.DataAnnotations.EditableAttribute", Confidence: 0.50, ConversionType: "manual"},
	"SQLite.MaxLength":                  {TargetAPI: "System.ComponentModel.DataAnnotations.StringLengthAttribute", ConversionType: "wrapper", Confidence: 0.80},
	"SQLite.Indexed":                    {TargetAPI: "System.ComponentModel.DataAnnotations.IndexAttribute", Confidence: 0.40, ConversionType: "manual"},
	"SQLite.IgnoreColumn":               {TargetAPI: "System.ComponentModel.DataAnnotations.BindExcludeAttribute", Confidence: 0.30, ConversionType: "manual"},
	"SQLite.WriteTable":                 {TargetAPI: "", Confidence: 0.20, ConversionType: "unsupported"},
	"SQLite.TableQuery":                 {TargetAPI: "Microsoft.Data.Sqlite.SqliteCommand", Confidence: 0.40, ConversionType: "manual"},
	"SQLite.PreparedSqlLiteInsertCommand": {TargetAPI: "Microsoft.Data.Sqlite.SqliteCommand", Confidence: 0.40, ConversionType: "manual"},
	"SQLite.ISQLiteConnection":          {TargetAPI: "Microsoft.Data.Sqlite.SqliteConnection", Confidence: 0.50, ConversionType: "wrapper"},
	"SQLite.ISQLiteLite":                {TargetAPI: "", Confidence: 0.10, ConversionType: "unsupported"},
}

// xamarinEssentialsMappings contains mappings for Xamarin.Essentials specifically.
// These are often the trickiest because MAUI Essentials moved many APIs.
var xamarinEssentialsMappings = map[string]APIMapping{
	"Xamarin.Essentials.Accelerometer.Start":     {TargetAPI: "Microsoft.Maui.Devices.Sensor.Accelerometer.Start", ConversionType: "direct", Confidence: 0.85},
	"Xamarin.Essentials.Accelerometer.Stop":      {TargetAPI: "Microsoft.Maui.Devices.Sensor.Accelerometer.Stop", ConversionType: "direct", Confidence: 0.85},
	"Xamarin.Essentials.Accelerometer.ReadingChanged": {TargetAPI: "Microsoft.Maui.Devices.Sensor.Accelerometer.AccelerometerReadingChanged", ConversionType: "wrapper", Confidence: 0.80},
	"Xamarin.Essentials.Compass":                   {TargetAPI: "Microsoft.Maui.Devices.Sensor.Compass", ConversionType: "direct", Confidence: 0.80},
	"Xamarin.Essentials.Compass.ReadingChanged":    {TargetAPI: "Microsoft.Maui.Devices.Sensor.Compass.CompassReadingChanged", ConversionType: "wrapper", Confidence: 0.75},
	"Xamarin.Essentials.Gyroscope.Start":           {TargetAPI: "Microsoft.Maui.Devices.Sensor.Gyroscope.Start", ConversionType: "direct", Confidence: 0.85},
	"Xamarin.Essentials.Magnetometer.Start":        {TargetAPI: "Microsoft.Maui.Devices.Sensor.Magnetometer.Start", ConversionType: "direct", Confidence: 0.85},
	"Xamarin.Essentials.OrientationSensor":         {TargetAPI: "Microsoft.Maui.Devices.Sensor.OrientationSensor", ConversionType: "direct", Confidence: 0.80},
	"Xamarin.Essentials.Barometer":                 {TargetAPI: "Microsoft.Maui.Devices.Sensor.Barometer", ConversionType: "direct", Confidence: 0.75},
	"Xamarin.Essentials.ActivityViewState":         {TargetAPI: "", Confidence: 0.10, ConversionType: "unsupported"},
	"Xamarin.Essentials.AppState":                  {TargetAPI: "", Confidence: 0.10, ConversionType: "unsupported"},
	"Xamarin.Essentials.BackgroundService":         {TargetAPI: "Microsoft.Maui.ApplicationModel.Background.BackgroundService", ConversionType: "wrapper", Confidence: 0.70},
	"Xamarin.Essentials.DeviceInfo.Platform":      {TargetAPI: "", Confidence: 0.10, ConversionType: "unsupported"},
	"Xamarin.Essentials.DeviceInfo.Version":       {TargetAPI: "Microsoft.Maui.ApplicationModel.AppInfo.Version", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Essentials.DeviceInfo.VersionString": {TargetAPI: "Microsoft.Maui.ApplicationModel.AppInfo.VersionString", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Essentials.DeviceInfo.AppName":       {TargetAPI: "Microsoft.Maui.ApplicationModel.AppInfo.Name", ConversionType: "direct", Confidence: 0.90},
	"Xamarin.Essentials.DeviceInfo.Idiom":       {TargetAPI: "Microsoft.Maui.Devices.DeviceInfo.Idiom", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Essentials.DeviceInfo.Modifier":      {TargetAPI: "", Confidence: 0.10, ConversionType: "unsupported"},
	"Xamarin.Essentials.DeviceInfo.DeviceType":   {TargetAPI: "Microsoft.Maui.Devices.DeviceInfo.DeviceType", ConversionType: "direct", Confidence: 0.90},
	"Xamarin.Essentials.DeviceInfo":               {TargetAPI: "Microsoft.Maui.Devices.DeviceInfo", ConversionType: "direct", Confidence: 0.99},
}

// xamarinMessagingCenterMappings maps Xamarin.Forms.MessagingCenter APIs to
// CommunityToolkit.Mvvm.Messaging (WeakReferenceMessenger).
var xamarinMessagingCenterMappings = map[string]APIMapping{
	"Xamarin.Forms.MessagingCenter":               {TargetAPI: "CommunityToolkit.Mvvm.Messaging.WeakReferenceMessenger.Default", ConversionType: "wrapper", Confidence: 0.90},
	"Xamarin.Forms.MessagingCenter.Subscribe":     {TargetAPI: "WeakReferenceMessenger.Default.Register", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Forms.MessagingCenter.Unsubscribe":   {TargetAPI: "WeakReferenceMessenger.Default.Unregister", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Forms.MessagingCenter.Send":          {TargetAPI: "WeakReferenceMessenger.Default.Send", ConversionType: "wrapper", Confidence: 0.90},
	"Xamarin.Forms.MessagingCenter.Center":       {TargetAPI: "WeakReferenceMessenger.Default", ConversionType: "direct", Confidence: 0.80},
}

// xamarinAppPropertiesMappings maps Xamarin.Forms.Application.Current.Properties
// to Microsoft.Maui.Storage.Preferences.
var xamarinAppPropertiesMappings = map[string]APIMapping{
	"Xamarin.Forms.Application.Current.Properties": {TargetAPI: "Microsoft.Maui.Storage.Preferences.Default", ConversionType: "wrapper", Confidence: 0.90},
}

// xamarinDeviceRuntimeMappings maps Xamarin.Forms.Device.RuntimePlatform
// to Microsoft.Maui.Devices.DeviceInfo.Current.Platform.
var xamarinDeviceRuntimeMappings = map[string]APIMapping{
	"Xamarin.Forms.Device.RuntimePlatform":       {TargetAPI: "Microsoft.Maui.Devices.DeviceInfo.Current.Platform", ConversionType: "wrapper", Confidence: 0.90},
	"Xamarin.Forms.Device.RuntimePlatform.Android":  {TargetAPI: "Microsoft.Maui.Devices.DevicePlatform.Android", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.Device.RuntimePlatform.iOS":      {TargetAPI: "Microsoft.Maui.Devices.DevicePlatform.iOS", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.Device.RuntimePlatform.UWP":      {TargetAPI: "Microsoft.Maui.Devices.DevicePlatform.WinUI", ConversionType: "direct", Confidence: 0.90},
	"Xamarin.Forms.Device.OS":                     {TargetAPI: "Microsoft.Maui.Devices.DeviceInfo.Current.Platform", ConversionType: "wrapper", Confidence: 0.85},
	"Xamarin.Forms.TargetPlatform.Android":        {TargetAPI: "Microsoft.Maui.Devices.DevicePlatform.Android", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.TargetPlatform.iOS":            {TargetAPI: "Microsoft.Maui.Devices.DevicePlatform.iOS", ConversionType: "direct", Confidence: 0.95},
	"Xamarin.Forms.TargetPlatform.UWP":            {TargetAPI: "Microsoft.Maui.Devices.DevicePlatform.WinUI", ConversionType: "direct", Confidence: 0.90},
	"Xamarin.Forms.TargetPlatform.WinPhone":       {TargetAPI: "Microsoft.Maui.Devices.DevicePlatform.WinUI", ConversionType: "direct", Confidence: 0.85},
	"Xamarin.Forms.TargetPlatform.WinRT":          {TargetAPI: "Microsoft.Maui.Devices.DevicePlatform.WinUI", ConversionType: "direct", Confidence: 0.85},
	"Xamarin.Forms.Device.OnPlatform":             {TargetAPI: "Microsoft.Maui.Controls.OnPlatform", ConversionType: "direct", Confidence: 0.95},
}

// GetXamarinToMauiMappings returns all mappings for the xamarin → maui conversion.
func GetXamarinToMauiMappings() map[string]APIMapping {
	result := make(map[string]APIMapping)
	for k, v := range xamarinToMauiMappings {
		result[k] = v
	}
	for k, v := range xamarinEssentialsMappings {
		result[k] = v
	}
	for k, v := range xamarinMessagingCenterMappings {
		result[k] = v
	}
	for k, v := range xamarinAppPropertiesMappings {
		result[k] = v
	}
	for k, v := range xamarinDeviceRuntimeMappings {
		result[k] = v
	}
	return result
}