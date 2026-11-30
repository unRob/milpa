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

func CodeBlockDark(bg string) *ansi.Chroma {
	return &ansi.Chroma{
		Text: ansi.StylePrimitive{
			Color:           new("#C4C4C4"),
			BackgroundColor: new(bg),
		},
		Error: ansi.StylePrimitive{
			Color:           new("#F1F1F1"),
			BackgroundColor: new("#F05B5B"),
		},
		Comment: ansi.StylePrimitive{
			Color: new("#676767"),
		},
		CommentPreproc: ansi.StylePrimitive{
			Color: new("#FF875F"),
		},
		Keyword: ansi.StylePrimitive{
			Color: new("#00AAFF"),
		},
		KeywordReserved: ansi.StylePrimitive{
			Color: new("#FF5FD2"),
		},
		KeywordNamespace: ansi.StylePrimitive{
			Color: new("#FF5F87"),
		},
		KeywordType: ansi.StylePrimitive{
			Color: new("#6E6ED8"),
		},
		Operator: ansi.StylePrimitive{
			Color: new("#EF8080"),
		},
		Punctuation: ansi.StylePrimitive{
			Color: new("#E8E8A8"),
		},
		Name: ansi.StylePrimitive{
			Color: new("#C4C4C4"),
		},
		NameBuiltin: ansi.StylePrimitive{
			Color: new("#FF8EC7"),
		},
		NameTag: ansi.StylePrimitive{
			Color: new("#B083EA"),
		},
		NameAttribute: ansi.StylePrimitive{
			Color: new("#7A7AE6"),
		},
		NameClass: ansi.StylePrimitive{
			Color:     new("#F1F1F1"),
			Underline: boolptr(true),
			Bold:      boolptr(true),
		},
		NameDecorator: ansi.StylePrimitive{
			Color: new("#FFFF87"),
		},
		NameFunction: ansi.StylePrimitive{
			Color: new("#00D787"),
		},
		LiteralNumber: ansi.StylePrimitive{
			Color: new("#6EEFC0"),
		},
		LiteralString: ansi.StylePrimitive{
			Color: new("#C69669"),
		},
		LiteralStringEscape: ansi.StylePrimitive{
			Color: new("#AFFFD7"),
		},
		GenericDeleted: ansi.StylePrimitive{
			Color: new("#FD5B5B"),
		},
		GenericEmph: ansi.StylePrimitive{
			Italic: boolptr(true),
		},
		GenericInserted: ansi.StylePrimitive{
			Color: new("#00D787"),
		},
		GenericStrong: ansi.StylePrimitive{
			Bold: boolptr(true),
		},
		GenericSubheading: ansi.StylePrimitive{
			Color: new("#777777"),
		},
		Background: ansi.StylePrimitive{
			BackgroundColor: new(bg),
		},
	}
}

func CodeBlockLight(bg string) *ansi.Chroma {
	return &ansi.Chroma{
		Text: ansi.StylePrimitive{
			Color:           new("#2A2A2A"),
			BackgroundColor: new(bg),
		},
		Error: ansi.StylePrimitive{
			Color:           new("#F1F1F1"),
			BackgroundColor: new("#FF5555"),
		},
		Comment: ansi.StylePrimitive{
			Color: new("#8D8D8D"),
		},
		CommentPreproc: ansi.StylePrimitive{
			Color: new("#FF875F"),
		},
		Keyword: ansi.StylePrimitive{
			Color: new("#279EFC"),
		},
		KeywordReserved: ansi.StylePrimitive{
			Color: new("#FF5FD2"),
		},
		KeywordNamespace: ansi.StylePrimitive{
			Color: new("#FB406F"),
		},
		KeywordType: ansi.StylePrimitive{
			Color: new("#7049C2"),
		},
		Operator: ansi.StylePrimitive{
			Color: new("#FF2626"),
		},
		Punctuation: ansi.StylePrimitive{
			Color: new("#FA7878"),
		},
		NameBuiltin: ansi.StylePrimitive{
			Color: new("#0A1BB1"),
		},
		NameTag: ansi.StylePrimitive{
			Color: new("#581290"),
		},
		NameAttribute: ansi.StylePrimitive{
			Color: new("#8362CB"),
		},
		NameClass: ansi.StylePrimitive{
			Color:     new("#212121"),
			Underline: boolptr(true),
			Bold:      boolptr(true),
		},
		NameConstant: ansi.StylePrimitive{
			Color: new("#581290"),
		},
		NameDecorator: ansi.StylePrimitive{
			Color: new("#A3A322"),
		},
		NameFunction: ansi.StylePrimitive{
			Color: new("#019F57"),
		},
		LiteralNumber: ansi.StylePrimitive{
			Color: new("#22CCAE"),
		},
		LiteralString: ansi.StylePrimitive{
			Color: new("#7E5B38"),
		},
		LiteralStringEscape: ansi.StylePrimitive{
			Color: new("#00AEAE"),
		},
		GenericDeleted: ansi.StylePrimitive{
			Color: new("#FD5B5B"),
		},
		GenericEmph: ansi.StylePrimitive{
			Italic: boolptr(true),
		},
		GenericInserted: ansi.StylePrimitive{
			Color: new("#00D787"),
		},
		GenericStrong: ansi.StylePrimitive{
			Bold: boolptr(true),
		},
		GenericSubheading: ansi.StylePrimitive{
			Color: new("#777777"),
		},
		Background: ansi.StylePrimitive{
			BackgroundColor: new(bg),
		},
	}
}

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
				BackgroundColor: new("#204a27"),
			},
		},
		Chroma: CodeBlockDark("#204a27"),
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
				// BackgroundColor: new("#cee3c4"),
			},
		},

		Chroma: CodeBlockLight("#f2f4c7"),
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

		Chroma: CodeBlockDark("#373737"),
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
				Color:           new("22"),
				BackgroundColor: new("193"),
			},
		},

		Chroma: CodeBlockLight("193"),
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
