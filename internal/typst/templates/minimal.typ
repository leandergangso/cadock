#import "engine.typ": invoice_engine, currency

#let conf(data) = {
  show: invoice_engine.with(
    primary-color: rgb("#333333"),
    data: data
  )

  // Header: Simple and stacked
  grid(columns: (1fr, 1fr),
    text(24pt, weight: 300)[#data.type],
    align(right)[ #if data.logo != "" { image(data.logo, width: 80pt) } ],
  )
  v(1em)
  
  grid(columns: (1fr, 1fr),
    [
      #text(weight: "bold")[From:] \
      #data.seller.name \
      #data.seller.address
    ],
    align(right)[
      #text(weight: "bold")[To:] \
      #data.customer.name \
      #data.customer.address
    ]
  )

  v(3em)
  
  // Table with NO vertical lines for that "Modern" look
  set table(stroke: none)
  table(
    columns: (1fr, 40pt, 80pt, 80pt),
    table.header(
      [Item], [Qty], [Price], [Total],
      table.hline(stroke: 0.5pt + black)
    ),
    ..data.items.map(it => (
      it.description,
      str(it.quantity),
      currency(it.unit_price),
      currency(it.total)
    )).flatten(),
    table.hline(start: 2, stroke: 0.5pt + gray)
  )

  align(right)[
    #set text(size: 11pt)
    *Grand Total: #currency(data.totals.grand_total)*
  ]
}
