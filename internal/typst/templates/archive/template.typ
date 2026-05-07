#let invoice(title: "", authors: (), body) = {
  // Set the document's basic properties
  set document(author: authors, title: title)
  set page(
    paper: "a4",
    margin: (x: 2cm, y: 2.5cm),
    header: align(right, text(8pt, gray)[#title]),
    footer: [
      #set text(8pt, gray)
      #grid(
        columns: (1fr, 1fr),
        [eInvoiceAPI.eu — Confidential],
        align(right, context counter(page).display())
      )
    ]
  )

  // Configure text and headings
  set text(font: "Inter", size: 11pt, lang: "en")
  show heading: set text(fill: rgb("#1a202c"))
  
  // Custom styling for links
  show link: set text(fill: blue.darken(20%))

  // Title page logic
  v(1fr)
  align(center)[
    #text(2em, weight: 700)[#title]
    #v(1.2em)
    #authors.join(", ")
  ]
  v(2fr)
  pagebreak()

  body
}
