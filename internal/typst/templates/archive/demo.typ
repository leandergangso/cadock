// ==============================
// Base Typst Template
// Opinionated, minimal, extensible
// ==============================

// -------- Metadata --------
#let meta = (
  title: "Document Title",
  subtitle: "Optional subtitle",
  author: "Leander",
  date: datetime.today().display(),
)

// -------- Page Setup --------
#set page(
  paper: "a4",
  margin: (top: 2.5cm, bottom: 2.5cm, left: 2.8cm, right: 2.8cm),
)

// -------- Fonts --------
// Swap freely later
#set text(
  font: "Adwaita Mono",
  size: 11pt,
)

#set heading(
)

// -------- Colors --------
#let colors = (
  text: rgb("#111111"),
  muted: rgb("#666666"),
  accent: rgb("#2563eb"),
  border: rgb("#e5e7eb"),
)

#set text(fill: colors.text)

// -------- Headings --------
#set heading(level: 1, size: 20pt)
#set heading(level: 2, size: 15pt)
#set heading(level: 3, size: 12pt)

// -------- Paragraphs --------
#set par(justify: false)

// -------- Lists --------
#set list(
  spacing: 0.4em,
  indent: 1.2em,
)

// -------- Links --------
#set link(
  underline: false,
  fill: colors.accent,
)

// -------- Code --------
#set raw(
  font: "JetBrains Mono",
  size: 9.5pt,
  background: luma(245),
  radius: 4pt,
  padding: 8pt,
)

// -------- Reusable Blocks --------
#let note(body) = block(
  inset: 10pt,
  radius: 4pt,
  fill: luma(245),
  stroke: colors.border,
)[
  body
]

#let callout(title, body) = block(
  inset: 12pt,
  radius: 6pt,
  stroke: colors.accent,
)[
  *#title*  
  #body
]

// -------- Title Page --------
#align(center)[
  #v(80pt)
  #text(size: 26pt, weight: "bold")[meta.title]
  #v(10pt)
  #text(size: 14pt, fill: colors.muted)[meta.subtitle]
  #v(20pt)
  #text(fill: colors.muted)[meta.author]
  #text(fill: colors.muted)[meta.date]
]

#pagebreak()

// -------- Footer --------
#set page(
  footer: align(center)[
    #text(size: 9pt, fill: colors.muted)[
      #meta.title · Page #counter(page)
    ]
  ]
)
