#let invoice(
  seller: (name: "", address: "", city: "", vat_id: ""),
  buyer: (name: "", address: "", city: "", vat_id: ""),
  meta: (id: "", date: "", due_date: "", currency: "EUR"),
  items: (), // List of (desc, qty, unit_price, tax_rate)
  footer_text: "",
  body
) = {
  set document(title: "Invoice " + meta.id, author: seller.name)
  set page(paper: "a4", margin: 2cm)
  set text(font: "Inter", size: 10pt)

  // 1. Header & Logo area
  grid(
    columns: (1fr, 1fr),
    text(24pt, weight: 700, fill: rgb("#2d3748"))[INVOICE],
    align(right)[
      #text(14pt, weight: 600)[#seller.name] \
      #seller.address \ #seller.city \ #seller.vat_id
    ]
  )

  v(4em)

  // 2. Client & Meta Info
  grid(
    columns: (1.2fr, 1fr),
    [
      #text(gray, size: 8pt)[BILL TO] \
      #text(11pt, weight: 600)[#buyer.name] \
      #buyer.address \ #buyer.city \
      #if buyer.vat_id != "" [VAT: #buyer.vat_id]
    ],
    align(right)[
      #grid(
        columns: (auto, auto),
        column-gutter: 1em,
        row-gutter: 0.8em,
        [Invoice #meta.id], [#meta.id],
        [Date:], [#meta.date],
        [Due Date:], [#meta.due_date],
      )
    ]
  )

  v(3em)

  // 3. Items Table (The core of ZUGFeRD data)
  table(
    columns: (1fr, 60pt, 80pt, 80pt),
    stroke: (x, y) => if y == 0 { (bottom: 1pt + black) } else { none },
    inset: 10pt,
    fill: (x, y) => if y == 0 { gray.lighten(90%) },
    [*Description*], [*Qty*], [*Unit Price*], [*Total*],
    ..items.map(it => (
      it.desc, 
      [#it.qty], 
      [#meta.currency #it.unit_price], 
      [#meta.currency #(it.qty * it.unit_price)]
    )).flatten()
  )

  // 4. Totals Calculation
  let subtotal = items.map(it => it.qty * it.unit_price).sum()
  
  v(1fr)
  align(right)[
    #block(width: 150pt)[
      #grid(
        columns: (1fr, 1fr),
        gutter: 1em,
        [Subtotal:], [#meta.currency #subtotal],
        [*Total:*], [*#meta.currency #subtotal*]
      )
    ]
  ]

  // 5. Legal Footer
  place(bottom)[
    #set text(8pt, gray)
    #line(length: 100%, stroke: 0.5pt + gray)
    #grid(
      columns: (1fr, 1fr),
      [#footer_text],
      align(right, context [Page #counter(page).display() of #counter(page).final().at(0)])
    )
  ]
}
