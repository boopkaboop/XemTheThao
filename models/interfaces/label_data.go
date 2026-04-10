package interfaces

type ILabelData struct {
	Position  Position    `json:"position"`
	Text      interface{} `json:"text,omitempty"`       // string | IMultiLanguageText
	Icon      interface{} `json:"icon,omitempty"`       // string | IMultiLanguageText
	Color     interface{} `json:"color,omitempty"`      // string | IThemeColors
	TextColor interface{} `json:"text_color,omitempty"` // string | IThemeColors
}

type Position string

const (
	PositionTopLeft      Position = "top-left"
	PositionTopCenter    Position = "top-center"
	PositionTopRight     Position = "top-right"
	PositionCenterLeft   Position = "center-left"
	PositionCenter       Position = "center"
	PositionCenterRight  Position = "center-right"
	PositionBottomLeft   Position = "bottom-left"
	PositionBottomCenter Position = "bottom-center"
	PositionBottomRight  Position = "bottom-right"
)
