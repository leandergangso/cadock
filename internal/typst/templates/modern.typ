#import "engine.typ": invoice_engine, currency, girocode_block

#let conf(data) = {
  show: invoice_engine.with(
    primary-color: rgb("#1a73e8"),
    data: data
  )

  // Header
  grid(columns: (1fr, 1fr),
    [ #text(20pt, weight: "bold")[#data.type] ],
    align(right)[
      #if data.logo != "" { 
        block(radius: 8pt, clip: true, stroke: 0.5pt+luma(200), image(data.logo, width: 150pt)) 
      }
    ]
  )

  v(2em)

  // Items Table
  table(
    columns: (1fr, 40pt, 80pt, 80pt),
    inset: 8pt,
    align: (left, center, right, right),
    table.header([*Description*], [*Qty*], [*Unit Price*], [*Total*]),
    ..data.items.map(it => (
      it.description,
      str(it.quantity),
      currency(it.unit_price),
      currency(it.total)
    )).flatten()
  )
  
  // Total Summary
  align(right)[
    #block(width: 40%, [
      #grid(columns: (1fr, 1fr), gutter: 1em,
        [Subtotal:], [ #currency(data.totals.subtotal) ],
        [*Grand Total:*], [*#currency(data.totals.grand_total)*]
      )
    ])
  ]

  v(2em)

  grid(columns: (1fr, 1fr),
    [
      #text(weight: "bold")[Payment Instructions],
      IBAN: #data.seller.iban,
      BIC: #data.seller.bic,
    ],
    align(right, girocode_block(data.girocode_path)),
  )
}
