package decompiler

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/universalforge/backend/internal/ir"
)

type xamlAttr struct {
	Name  string
	Value string
}

type xamlNode struct {
	XMLName xml.Name
	Attrs   []xml.Attr
	Content string
	Child   []*xamlNode
	Raw     string
}

func parseXAMLSource(content string, pkg string, filePath string) []*parsedTypeDecl {
	var results []*parsedTypeDecl

	decoder := xml.NewDecoder(strings.NewReader(content))

	rootNode, err := decodeXAML(decoder)
	if err != nil {
		return nil
	}

	if rootNode == nil {
		return nil
	}

	className := ""
	for _, attr := range rootNode.Attrs {
		if attr.Name.Space == "http://schemas.microsoft.com/winfx/2009/xaml" && attr.Name.Local == "Class" {
			className = attr.Value
		}
	}

	if className == "" {
		className = "GeneratedPage"
	}

	parts := strings.Split(className, ".")
	if len(parts) > 1 {
		pkg = strings.Join(parts[:len(parts)-1], ".")
		className = parts[len(parts)-1]
	}

	td := &ir.TypeDecl{
		Name:       className,
		Package:    pkg,
		Kind:       ir.TypeClass,
		Visibility: ir.VisPublic,
	}

	rootElement := strings.TrimPrefix(rootNode.XMLName.Local, "x:")
	if rootElement == "Application" {
		td.Superclass = "Application"
	} else {
		td.Superclass = mapXAMLElementToMAUI(rootElement)
	}

	collectElements(td, rootNode)
	collectBindings(td, rootNode)

	td.PlatformHints = &ir.PlatformHints{
		AndroidComponent: "activity",
		IOSComponent:     "uiviewcontroller",
		WebFramework:     "react",
		IsComposable:     false,
	}

	var resources []ir.XAMLResource
	if rootElement == "Application" {
		resources = extractResourceDictionary(rootNode)
	}

	results = append(results, &parsedTypeDecl{
		td:        td,
		Methods:   td.Methods,
		Body:      content,
		Resources: resources,
	})

	return results
}

func decodeXAML(decoder *xml.Decoder) (*xamlNode, error) {
	var rootNode *xamlNode
	var stack []*xamlNode

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		switch t := token.(type) {
		case xml.StartElement:
			node := &xamlNode{
				XMLName: t.Name,
				Attrs:   t.Attr,
			}
			if rootNode == nil {
				rootNode = node
				stack = append(stack, node)
			} else if len(stack) > 0 {
				stack[len(stack)-1].Child = append(stack[len(stack)-1].Child, node)
				stack = append(stack, node)
			}
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].Content += string(t)
			}
		}
	}

	return rootNode, nil
}

func mapXAMLElementToMAUI(element string) string {
	mapping := map[string]string{
		"ContentPage":       "ContentPage",
		"ContentPresenter":  "ContentPresenter",
		"StackLayout":       "StackLayout",
		"Grid":              "Grid",
		"AbsoluteLayout":    "AbsoluteLayout",
		"RelativeLayout":    "RelativeLayout",
		"FlexLayout":        "FlexLayout",
		"Frame":             "Frame",
		"StackView":         "StackLayout",
		"Label":             "Label",
		"Entry":             "Entry",
		"Button":            "Button",
		"Image":             "Image",
		"BoxView":           "BoxView",
		"ListView":          "CollectionView",
		"CollectionView":    "CollectionView",
		"TableView":         "TableView",
		"Picker":            "Picker",
		"DatePicker":        "DatePicker",
		"TimePicker":        "TimePicker",
		"Slider":            "Slider",
		"Switch":            "Switch",
		"CheckBox":          "CheckBox",
		"ProgressBar":       "ProgressBar",
		"ScrollView":        "ScrollView",
		"Editor":            "Editor",
		"SearchBar":         "SearchBar",
		"ActivityIndicator": "ActivityIndicator",
		"CarouselView":      "CarouselView",
		"RefreshView":       "RefreshView",
		"Expander":          "Expander",
		"Border":            "Border",
		"Menu":              "Menu",
		"MenuItem":          "MenuItem",
		"ToolbarItem":       "ToolbarItem",
		"ResourceDictionary": "ResourceDictionary",
		"Color":             "Color",
		"DataTemplate":      "DataTemplate",
		"ViewCell":          "ViewCell",
		"OnPlatform":        "OnPlatform",
	}

	if mapped, ok := mapping[element]; ok {
		return mapped
	}
	return element
}

func extractResourceDictionary(node *xamlNode) []ir.XAMLResource {
	var resources []ir.XAMLResource
	if node == nil {
		return resources
	}

	for _, child := range node.Child {
		if child.XMLName.Local == "Application.Resources" || child.XMLName.Local == "Resources" {
			for _, rdChild := range child.Child {
				if rdChild.XMLName.Local == "ResourceDictionary" {
					for _, entry := range rdChild.Child {
						key := ""
						value := ""
						entryType := entry.XMLName.Local
						for _, attr := range entry.Attrs {
							if attr.Name.Local == "x:Key" || attr.Name.Local == "Key" {
								key = attr.Value
								break
							}
						}
						if entry.Content != "" {
							value = strings.TrimSpace(entry.Content)
						} else {
							value = entry.Raw
						}
						if key != "" {
							resources = append(resources, ir.XAMLResource{
								Key:   key,
								Type:  entryType,
								Value: value,
							})
						}
					}
				}
			}
		}
	}

	return resources
}

func extractXAMLElementsRecursive(node *xamlNode, depth int) {
	if node == nil {
		return
	}
	name := strings.TrimPrefix(node.XMLName.Local, "x:")
	name = strings.TrimPrefix(name, "mc:")
	_ = fmt.Sprintf("element: %s (depth=%d)", name, depth)
	for _, child := range node.Child {
		extractXAMLElementsRecursive(child, depth+1)
	}
}

func collectElements(td *ir.TypeDecl, node *xamlNode) {
	if node == nil {
		return
	}

	collectElementsFromNode(td, node)

	for _, child := range node.Child {
		collectElements(td, child)
	}
}

func collectElementsFromNode(td *ir.TypeDecl, node *xamlNode) {
	if node == nil {
		return
	}

	elementName := strings.TrimPrefix(node.XMLName.Local, "x:")
	elementName = strings.TrimPrefix(elementName, "mc:")

	for _, attr := range node.Attrs {
		if attr.Name.Local == "Name" {
			fieldName := toCamelCase(attr.Value)
			td.Fields = append(td.Fields, &ir.FieldDecl{
				Name:       fieldName,
				Type:       &ir.TypeRef{RawName: elementName},
				Visibility: ir.VisPublic,
			})
		}
	}

	for _, child := range node.Child {
		collectElementsFromNode(td, child)
	}
}

func collectBindings(td *ir.TypeDecl, node *xamlNode) {
	if node == nil {
		return
	}

	for _, attr := range node.Attrs {
		if strings.Contains(attr.Value, "{Binding") {
			binding := extractBindingName(attr.Value)
			if binding != "" {
				bindingField := "binding_" + binding
				td.Fields = append(td.Fields, &ir.FieldDecl{
					Name:       bindingField,
					Type:       &ir.TypeRef{RawName: "Binding"},
					Visibility: ir.VisPublic,
				})
			}
		}
	}

	collectXAMLEvents(td, node)

	for _, child := range node.Child {
		collectBindings(td, child)
	}
}

func extractBindingName(bindingExpr string) string {
	idx := strings.Index(bindingExpr, "{Binding ")
	if idx < 0 {
		idx = strings.Index(bindingExpr, "{Binding")
		if idx >= 0 {
			bindingExpr = bindingExpr[idx+len("{Binding"):]
		}
	} else {
		bindingExpr = bindingExpr[idx+len("{Binding "):]
	}

	if idx < 0 {
		return ""
	}

	endIdx := strings.Index(bindingExpr, "}")
	if endIdx >= 0 {
		bindingExpr = bindingExpr[:endIdx]
	}

	parts := strings.Split(bindingExpr, ",")
	if len(parts) > 0 {
		return strings.TrimSpace(parts[0])
	}
	return ""
}

func collectEvents(td *ir.TypeDecl, node *xamlNode) {
	if node == nil {
		return
	}

	for _, attr := range node.Attrs {
		if isEventAttribute(attr.Name.Local) {
			td.Methods = append(td.Methods, &ir.MethodDecl{
				Name:       attr.Value,
				ReturnType: ir.TypeVoid,
				Visibility: ir.VisPublic,
				Params: []*ir.ParamDecl{
					{Name: "sender", Type: &ir.TypeRef{RawName: "object"}},
					{Name: "e", Type: &ir.TypeRef{RawName: "EventArgs"}},
				},
			})
		}
	}

	for _, child := range node.Child {
		collectEvents(td, child)
	}
}

func collectXAMLEvents(td *ir.TypeDecl, node *xamlNode) {
	if node == nil {
		return
	}

	for _, attr := range node.Attrs {
		if isEventAttribute(attr.Name.Local) {
			alreadyExists := false
			for _, m := range td.Methods {
				if m.Name == attr.Value {
					alreadyExists = true
					break
				}
			}
			if !alreadyExists {
				td.Methods = append(td.Methods, &ir.MethodDecl{
					Name:       attr.Value,
					ReturnType: ir.TypeVoid,
					Visibility: ir.VisPublic,
					Params: []*ir.ParamDecl{
						{Name: "sender", Type: &ir.TypeRef{RawName: "object"}},
						{Name: "e", Type: &ir.TypeRef{RawName: "EventArgs"}},
					},
				})
			}
		}
	}

	for _, child := range node.Child {
		collectXAMLEvents(td, child)
	}
}

func isEventAttribute(name string) bool {
	events := map[string]bool{
		"Clicked":               true,
		"Tapped":                true,
		"ItemSelected":          true,
		"IndexChanged":          true,
		"CheckedChanged":        true,
		"TextChanged":           true,
		"Focused":               true,
		"Unfocused":             true,
		"SizeChanged":           true,
		"Appearing":             true,
		"Disappearing":          true,
		"BindingContextChanged": true,
		"Loaded":                true,
		"Unloaded":              true,
		"PropertyChanged":       true,
		"CollectionChanged":     true,
	}
	return events[name]
}

func extractXALBindings(content string) []string {
	var bindings []string

	idx := strings.Index(content, "{Binding")
	for idx >= 0 {
		start := idx + len("{Binding")
		if start < len(content) && content[start] == ' ' {
			start++
		}
		endIdx := strings.Index(content[start:], "}")
		if endIdx < 0 {
			break
		}
		bindingExpr := content[start : start+endIdx]
		parts := strings.Split(bindingExpr, ",")
		if len(parts) > 0 {
			binding := strings.TrimSpace(parts[0])
			if binding != "" {
				bindings = append(bindings, binding)
			}
		}
		content = content[start+endIdx+1:]
		idx = strings.Index(content, "{Binding")
	}

	return bindings
}

func extractXAMLEvents(content string) []string {
	var events []string
	handlers := []string{
		"Clicked", "Tapped", "ItemSelected", "IndexChanged",
		"CheckedChanged", "TextChanged", "Focused", "Unfocused",
		"SizeChanged", "Appearing", "Disappearing", "Loaded",
		"Unloaded", "PropertyChanged", "CollectionChanged",
	}

	for _, h := range handlers {
		idx := strings.Index(content, h+"=\"")
		for idx >= 0 {
			start := idx + len(h)+2
			end := strings.Index(content[start:], "\"")
			if end < 0 {
				break
			}
			handler := content[start : start+end]
			if handler != "" {
				events = append(events, handler)
			}
			content = content[start+end+1:]
			idx = strings.Index(content, h+"=\"")
		}
	}

	return events
}

func toCamelCase(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

func extractNamespaceFromXAML(content string) string {
	xClassIdx := strings.Index(content, `x:Class="`)
	if xClassIdx < 0 {
		return ""
	}
	start := xClassIdx + len(`x:Class="`)
	end := strings.Index(content[start:], `"`)
	if end < 0 {
		return ""
	}
	className := content[start : start+end]
	parts := strings.Split(className, ".")
	if len(parts) > 1 {
		return strings.Join(parts[:len(parts)-1], ".")
	}
	return ""
}

func findXAMLElement(content string) string {
	decoder := xml.NewDecoder(strings.NewReader(content))
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		if se, ok := token.(xml.StartElement); ok {
			return strings.TrimPrefix(se.Name.Local, "x:")
		}
	}
	return "ContentPage"
}

func extractClassFromXAML(content string) string {
	xClassIdx := strings.Index(content, `x:Class="`)
	if xClassIdx < 0 {
		return ""
	}
	start := xClassIdx + len(`x:Class="`)
	end := strings.Index(content[start:], `"`)
	if end < 0 {
		return ""
	}
	className := content[start : start+end]
	parts := strings.Split(className, ".")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}

func xamlFilePath(td *parsedTypeDecl) string {
	pkgPath := strings.ReplaceAll(td.td.Package, ".", "/")
	return fmt.Sprintf("%s/%s.xaml", pkgPath, td.td.Name)
}
