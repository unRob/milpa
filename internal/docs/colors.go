// SPDX-License-Identifier: Apache-2.0
// Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>
package docs

import (
	"os"

	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/unrob/milpa/internal/constants"
)

func new(str string) *string { return &str }

func uintPointer(number uint) *uint { return &number }

func boolptr(b bool) *bool { return &b }

var MilpaNoTTY = ansi.StyleConfig{
	Document: ansi.StyleBlock{
		Margin: uintPointer(0),
		StylePrimitive: ansi.StylePrimitive{
			Color:       nil,
			BlockPrefix: "\n",
			BlockSuffix: "\n",
		},
	},
	List: ansi.StyleList{
		LevelIndent: 2,
		StyleBlock: ansi.StyleBlock{
			Margin: uintPointer(2),
		},
	},
	Item: ansi.StylePrimitive{
		BlockPrefix: "• ",
	},
	Strikethrough: ansi.StylePrimitive{
		CrossedOut: boolptr(true),
	},
	Emph: ansi.StylePrimitive{
		Italic: boolptr(false),
	},
	Strong: ansi.StylePrimitive{
		Bold: boolptr(false),
	},
	Link: ansi.StylePrimitive{
		Underline: boolptr(false),
	},
	LinkText: ansi.StylePrimitive{
		Bold: boolptr(false),
	},
	H1: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Bold:   boolptr(false),
			Prefix: "# ", // nolint:goconst
			Suffix: "",
		},
	},
	H2: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "## ", // nolint:goconst
		},
	},
	H3: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "### ", // nolint:goconst
		},
	},
	H4: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "#### ", // nolint:goconst
		},
	},
	H5: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "##### ", // nolint:goconst
		},
	},
	H6: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "###### ", // nolint:goconst
			Bold:   boolptr(false),
		},
	},
	Heading: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			BlockSuffix: "\n",
			Bold:        boolptr(false),
		},
	},
	Code: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "`",
			Suffix: "`",
		},
	},
}

var MilpaTrueColorDark = ansi.StyleConfig{
	Document: ansi.StyleBlock{
		Margin: uintPointer(0),
		StylePrimitive: ansi.StylePrimitive{
			Color:       nil,
			BlockPrefix: "\n",
			BlockSuffix: "\n",
		},
	},
	List: ansi.StyleList{
		LevelIndent: 2,
		StyleBlock: ansi.StyleBlock{
			Margin: uintPointer(2),
		},
	},
	Item: ansi.StylePrimitive{
		BlockPrefix: "• ",
	},
	Strikethrough: ansi.StylePrimitive{
		CrossedOut: boolptr(true),
	},
	Emph: ansi.StylePrimitive{
		Italic: boolptr(true),
	},
	Strong: ansi.StylePrimitive{
		Bold: boolptr(true),
	},
	Link: ansi.StylePrimitive{
		Color:     new("30"),
		Underline: boolptr(true),
	},
	LinkText: ansi.StylePrimitive{
		Color: new("35"),
		Bold:  boolptr(true),
	},
	H1: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:           new("#cefcd3"),
			BackgroundColor: new("#2b3c2d"),
			Bold:            boolptr(true),
			Prefix:          " ",
			Suffix:          " ",
		},
	},
	H2: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "## ",
		},
	},
	H3: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "### ",
		},
	},
	H4: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "#### ",
		},
	},
	H5: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "##### ",
		},
	},
	H6: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "###### ",
			Color:  new("35"),
			Bold:   boolptr(false),
		},
	},
	Heading: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			BlockSuffix: "\n",
			Color:       new("#c0e394"),
			Bold:        boolptr(true),
		},
	},
	Code: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix:          " ",
			Suffix:          " ",
			Color:           new("#96b452"),
			BackgroundColor: new("#132b17"),
		},
	},
	CodeBlock: ansi.StyleCodeBlock{
		StyleBlock: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color:           new("230"),
				BackgroundColor: new("22"),
			},
		},

		Chroma: styles.DarkStyleConfig.CodeBlock.Chroma,
	},
}

var MilpaTrueColorLight = ansi.StyleConfig{
	Document: ansi.StyleBlock{
		Margin: uintPointer(0),
		StylePrimitive: ansi.StylePrimitive{
			Color:       nil,
			BlockPrefix: "\n",
			BlockSuffix: "\n",
		},
	},
	List: ansi.StyleList{
		LevelIndent: 2,
		StyleBlock: ansi.StyleBlock{
			Margin: uintPointer(2),
		},
	},
	Item: ansi.StylePrimitive{
		BlockPrefix: "• ",
	},
	Strikethrough: ansi.StylePrimitive{
		CrossedOut: boolptr(true),
	},
	Emph: ansi.StylePrimitive{
		Italic: boolptr(true),
	},
	Strong: ansi.StylePrimitive{
		Bold: boolptr(true),
	},
	Link: ansi.StylePrimitive{
		Color:     new("30"),
		Underline: boolptr(true),
	},
	LinkText: ansi.StylePrimitive{
		Color: new("35"),
		Bold:  boolptr(true),
	},
	H1: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:           new("#cefcd3"),
			BackgroundColor: new("#2b3c2d"),
			Bold:            boolptr(true),
			Prefix:          " ",
			Suffix:          " ",
		},
	},
	H2: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "## ",
		},
	},
	H3: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "### ",
		},
	},
	H4: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "#### ",
		},
	},
	H5: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "##### ",
		},
	},
	H6: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "###### ",
			Color:  new("35"),
			Bold:   boolptr(false),
		},
	},
	Heading: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			BlockSuffix: "\n",
			Color:       new("#12731D"),
			Bold:        boolptr(true),
		},
	},
	Code: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix:          " ",
			Suffix:          " ",
			Color:           new("#12731D"),
			BackgroundColor: new("#cee3c4"),
		},
	},
	CodeBlock: ansi.StyleCodeBlock{
		StyleBlock: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color:           new("230"),
				BackgroundColor: new("22"),
			},
		},

		Chroma: styles.LightStyleConfig.CodeBlock.Chroma,
	},
}

var MilpaDark = ansi.StyleConfig{
	Document: ansi.StyleBlock{
		Margin: uintPointer(0),
		StylePrimitive: ansi.StylePrimitive{
			Color:       nil,
			BlockPrefix: "\n",
			BlockSuffix: "\n",
		},
	},
	List: ansi.StyleList{
		StyleBlock: ansi.StyleBlock{
			Margin: uintPointer(2),
		},
	},
	H1: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:           new("193"),
			BackgroundColor: new("22"),
			Bold:            boolptr(true),
		},
	},
	Heading: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color: new("193"),
			Bold:  boolptr(true),
		},
	},
	Code: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:           new("230"),
			BackgroundColor: new("22"),
		},
	},
	CodeBlock: ansi.StyleCodeBlock{
		StyleBlock: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color:           new("230"),
				BackgroundColor: new("22"),
			},
		},

		Chroma: styles.DarkStyleConfig.CodeBlock.Chroma,
	},
}

var MilpaLight = ansi.StyleConfig{
	Document: ansi.StyleBlock{
		Margin: uintPointer(0),
		StylePrimitive: ansi.StylePrimitive{
			Color:       nil,
			BlockPrefix: "\n",
			BlockSuffix: "\n",
		},
	},
	List: ansi.StyleList{
		StyleBlock: ansi.StyleBlock{
			Margin: uintPointer(2),
		},
	},
	H1: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:           new("193"),
			BackgroundColor: new("22"),
			Bold:            boolptr(true),
			Prefix:          " ",
			Suffix:          " ",
		},
	},
	H2: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "## ",
		},
	},
	H3: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "### ",
		},
	},
	H4: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "#### ",
		},
	},
	H5: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "##### ",
		},
	},
	H6: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: "###### ",
			Color:  new("35"),
			Bold:   boolptr(false),
		},
	},
	Heading: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:       new("28"),
			Bold:        boolptr(true),
			BlockSuffix: "\n",
		},
	},
	Code: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:           new("22"),
			BackgroundColor: new("194"),
		},
	},
	CodeBlock: ansi.StyleCodeBlock{
		StyleBlock: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color:           new("230"),
				BackgroundColor: new("22"),
			},
		},

		Chroma: styles.LightStyleConfig.CodeBlock.Chroma,
	},
}

func init() {
	styles.LightStyleConfig = MilpaTrueColorLight
	styles.DarkStyleConfig = MilpaTrueColorDark
	styles.NoTTYStyleConfig = MilpaNoTTY
	if os.Getenv(constants.EnvVarColorBitDepth) != "truecolor" {
		styles.LightStyleConfig = MilpaLight
		styles.DarkStyleConfig = MilpaDark
	}
}
