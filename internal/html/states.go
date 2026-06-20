package html

const (
	HTMLStateStart = iota
	HTMLStateTagName
	HTMLStateAttributeName
	HTMLStateAttributeValue
	HTMLStateText
)
