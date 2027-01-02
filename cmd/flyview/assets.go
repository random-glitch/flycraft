package main

import _ "embed"

//go:embed page.html
var pageHTML string

//go:embed page.css
var pageCSS string

//go:embed logic.js
var logicJS string

//go:embed page.js
var pageJS string
