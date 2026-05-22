package knowledge

import "strings"

func CleanDocument(doc Document) Document {
	doc.Type = normalizeType(doc.Type)
	doc.Service = normalizeKey(doc.Service)
	doc.System = normalizeKey(doc.System)
	doc.Title = strings.TrimSpace(doc.Title)
	doc.SourceURI = strings.TrimSpace(doc.SourceURI)
	if doc.Metadata == nil {
		doc.Metadata = map[string]any{}
	}
	doc.Metadata["service"] = doc.Service
	doc.Metadata["system"] = doc.System
	doc.Metadata["document_type"] = string(doc.Type)
	doc.Metadata["title"] = doc.Title
	doc.Metadata["source_uri"] = doc.SourceURI
	return doc
}

func normalizeType(t DocumentType) DocumentType {
	switch t {
	case DocumentTypeRunbook, DocumentTypePostmortem, DocumentTypeSOP, DocumentTypeServiceDoc:
		return t
	default:
		return DocumentTypeServiceDoc
	}
}

func normalizeKey(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "-")
	return value
}
