// Logic for currency and VAT summaries
#let currency(amt) = { str(decimal(amt)) + " €" }

#let invoice_engine(
  title: "INVOICE",
  primary-color: black,
  logo: none,
  data: (:),
  body
) = {
  set page(
    paper: "a4",
    margin: (x: 2cm, y: 3cm),
    footer: context [
      #set text(8pt, gray)
      #line(length: 100%, stroke: 0.5pt + gray)
      #grid(
        columns: (1fr, 1fr),
        [ #data.seller.name ],
        [ Page #counter(page).display() ],
      )
    ]
  )
  
  // Fix: Ensure table headers repeat on every page
  show table.cell.where(y: 0): set rect(fill: primary-color.lighten(90%))
  set text(font: "Inter", size: 10pt)
  
  body
}

#let girocode_block(path) = {
  if path != "" and path != none {
    block(inset: 5pt, stroke: 0.5pt + gray, radius: 4pt)[
      #stack(dir: ltr, spacing: 1em,
        image(path, width: 60pt),
        align(horizon, text(7pt, gray)[
          *Girocode* \
          Scan with your \
          banking app to pay.
        ])
      )
    ]
  }
}
