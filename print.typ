// print.typ
// System: theronstein-site
// Print the same public profile as the website using only Typst's bundled fonts.
#let profile = json("profile.json")
#let ink = rgb("#12233d")
#let slate = rgb("#435671")
#let blue = rgb("#254ac9")
#let rule = 0.7pt + rgb("#ccd6e5")
#let mono = "DejaVu Sans Mono"
#let email = profile.at("email", default: "")

#set document(title: profile.name + " | " + profile.title, author: profile.name, date: none)
#set page(
  paper: "us-letter",
  margin: (x: 48pt, top: 46pt, bottom: 55pt),
  footer: context {
    line(length: 100%, stroke: rule)
    v(7pt)
    text(font: mono, size: 8pt, fill: slate)[
      #profile.name #h(1fr) #counter(page).display("1 / 1", both: true)
    ]
  },
)
#set text(font: "Libertinus Serif", size: 10.5pt, fill: ink, lang: "en", hyphenate: false)
#set par(leading: 0.34em, spacing: 0pt)
#set list(indent: 0pt, body-indent: 13pt, spacing: 4pt, marker: text(blue)[•])
#show link: set text(fill: blue)
#show heading.where(level: 1): it => block(above: 0pt, below: 11pt)[
  #text(size: 33pt, weight: "bold", tracking: -0.4pt, it.body)
]
#show heading.where(level: 2): it => block(
  width: 100%, above: 16pt, below: 6pt, inset: (bottom: 6pt),
  stroke: (bottom: 1pt + blue),
)[
  #text(font: mono, size: 11pt, weight: "bold", tracking: 1pt, fill: blue, upper(it.body))
]

// Keep short final words with their neighbours in narrow paragraphs.
#let prose(value) = value.replace(regex(" ([^ ]+)$"), m => "\u{a0}" + m.captures.first())

#let entry(name, dates: none, subtitle: none, body) = block(
  width: 100%, breakable: false, above: 13pt, below: 0pt,
)[
  #text(size: 14pt, weight: "bold", name)
  #if dates != none {
    h(1fr)
    text(font: mono, size: 9pt, fill: slate, dates)
  }
  #if subtitle != none {
    v(7pt)
    text(fill: slate, subtitle)
  }
  #v(5pt)
  #body
]

#heading(level: 1, profile.name)
#text(size: 15pt, fill: blue, weight: "semibold", profile.title)
#v(10pt)
#let portfolio = "https://theronstein.com/projects"
#let contacts = (text(profile.location),)
#if email != none and email != "" {
  contacts.push(link("mailto:" + email, email))
}
#contacts.push(link("https://theronstein.com", "theronstein.com"))
#text(size: 10.5pt, fill: slate, contacts.join([#h(5pt)·#h(5pt)]))
#v(5pt)
#let online = ()
#for item in profile.links {
  online.push(link(item.url, item.url.replace(regex("^https?://(www\.)?|/$"), "")))
}
#text(size: 10.5pt, fill: slate, online.join([#h(5pt)·#h(5pt)]))
#v(15pt)
#prose(profile.summary)

#let studies() = [
== Independent software projects
#link(portfolio, [Explore all #profile.catalog.len() projects at theronstein.com/projects])
#for project in profile.projects {
  let repo = if "repository" in project {
    link("https://github.com/TheronStein/" + project.repository, "GitHub / " + project.repository)
  }
  entry(link(portfolio + "#" + project.id, project.name), dates: repo, list(..project.bullets.map(prose)))
}
]

== Work experience
#set list(spacing: 6pt)
#for job in profile.jobs {
  if "roles" in job {
    entry(job.title, dates: job.dates, [Kitchen and meat counter roles in Michigan and Texas.])
    pagebreak()
    studies()
    heading(level: 2, [Earlier experience])
    continue
  }
  let subtitle = text(weight: "semibold", job.company)
  if job.client != "" { subtitle += [ · #job.client assignment] }
  if job.location != "" { subtitle += [ · #job.location] }
  entry(
    job.title,
    dates: job.dates,
    subtitle: subtitle,
    list(..job.bullets.map(prose)),
  )
}

#set list(spacing: 4pt)
== Technical skills
#for group in profile.skills {
  block(width: 100%, inset: (y: 7pt), stroke: (bottom: rule))[
    #set text(size: 11pt)
    #grid(
      columns: (142pt, 1fr), column-gutter: 11pt,
      text(weight: "semibold", group.label),
      prose(group.items.join(", ")),
    )
  ]
}

== Education
#for study in profile.education {
  entry(study.school, dates: study.dates, study.description)
}
