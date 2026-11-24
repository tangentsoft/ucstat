/***********************************************************************
 internal/category - Long General_Category aliases (PropertyValueAliases).

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package category

// Long names are the stable UCD PropertyValueAliases long aliases for
// General_Category. The set is closed (30 values) and does not need a
// generated table.
var longNames = map[string]string{
	"Cc": "Control",
	"Cf": "Format",
	"Cn": "Unassigned",
	"Co": "Private_Use",
	"Cs": "Surrogate",
	"Ll": "Lowercase_Letter",
	"Lm": "Modifier_Letter",
	"Lo": "Other_Letter",
	"Lt": "Titlecase_Letter",
	"Lu": "Uppercase_Letter",
	"Mc": "Spacing_Mark",
	"Me": "Enclosing_Mark",
	"Mn": "Nonspacing_Mark",
	"Nd": "Decimal_Number",
	"Nl": "Letter_Number",
	"No": "Other_Number",
	"Pc": "Connector_Punctuation",
	"Pd": "Dash_Punctuation",
	"Pe": "Close_Punctuation",
	"Pf": "Final_Punctuation",
	"Pi": "Initial_Punctuation",
	"Po": "Other_Punctuation",
	"Ps": "Open_Punctuation",
	"Sc": "Currency_Symbol",
	"Sk": "Modifier_Symbol",
	"Sm": "Math_Symbol",
	"So": "Other_Symbol",
	"Zl": "Line_Separator",
	"Zp": "Paragraph_Separator",
	"Zs": "Space_Separator",
}

// Name returns the long General_Category alias for a short code
// (e.g. "Ll" → "Lowercase_Letter"). ok is false for unknown codes.
func Name(short string) (string, bool) {
	n, ok := longNames[short]
	return n, ok
}

// Label formats a short General_Category code for human display:
// "Lowercase_Letter (Ll)". Unknown codes are returned unchanged.
func Label(short string) string {
	if n, ok := Name(short); ok {
		return n + " (" + short + ")"
	}
	return short
}
