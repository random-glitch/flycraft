package flyview

import _ "embed"

//go:embed page.html
var pageHTML string

//go:embed page.css
var pageCSS string

//go:embed live.js
var liveJS string

//go:embed growth.js
var growthJS string

//go:embed curves.js
var curvesJS string

//go:embed page.js
var pageJS string
