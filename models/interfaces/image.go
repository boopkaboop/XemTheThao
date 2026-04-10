package interfaces

type ImageDisplay string
type ImageShape string

const (
	ImageDisplayCover   ImageDisplay = "cover"
	ImageDisplayContain ImageDisplay = "contain"
)

const (
	ImageShapeRound  ImageShape = "round"
	ImageShapeSquare ImageShape = "square"
)

type IImage struct {
	URL             string        `json:"url"`
	BackgroundColor *string       `json:"background_color,omitempty"`
	Height          *int          `json:"height,omitempty"`
	Width           *int          `json:"width,omitempty"`
	Display         *ImageDisplay `json:"display,omitempty"`
	Shape           *ImageShape   `json:"shape,omitempty"`
	Padding         *int          `json:"padding,omitempty"`
}
