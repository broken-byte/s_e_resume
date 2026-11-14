# My Software Engineering Resume

<img src="./se_resume.png" alt="Software Engineering Resume" style="border:1px solid black;">

## Context

I have a habit of keeping old resumes around purely for nostalgia. I also find myself needing to update my resume semi-frequently so recruiters can see the latest snapshot of my career. I thought, "What's a tool I could use to both automate version control and present the latest version?". Git, duh! So, voila :)

## How It's Built

[`resume.md`](resume.md) is the only file to edit. Run:

```bash
make
```

That writes three files in one style:

| File | What it's for |
|---|---|
| `se_resume.pdf` | Applications and email. Letter size, one page. |
| `se_resume.png` | The image above (300 dpi). |
| `se_resume.html` | A single self-contained web page that also works on phones. |

The build **fails if the PDF runs past one page**. When it succeeds, it prints how much room is left, e.g. `1 page, 21pt of room left (~1.3 bullet lines)`.

`make html` writes only the HTML. That's handy for quick looks in a browser while you edit.

### Writing `resume.md`

| Write | Get |
|---|---|
| `# Name` | Your name, top left |
| The first paragraph after it | The green subtitle ("Software engineer") |
| The list after that | The contact lines, top right |
| `## Experience` | A green section heading (shown in capitals) |
| `### Company, City - *Title*` | An entry header: the company in bold, the `*title*` in gray italics |
| The line right under an entry header | The gray date line |
| `- text` | A bullet |
| `==30%==` | A green metric |
| `[text](https://…)` | A blue link |
| `<!-- sidebar -->` | Everything after this line goes in the right column (Skills, Education) |

To see how a change affects the page, run `make` and check the "room left" line. If the build fails at two pages, tighten the newest edit.

### Requirements

- Go
- Google Chrome or Chromium, used to print the PDF. If yours isn't in a standard spot, set `CHROME=/path/to/chrome`.
- Poppler, which provides `pdfinfo`, `pdftotext` and `pdftoppm`: `brew install poppler`

### Layout

The look reproduces the Google Docs "Spearmint" template the resume used to live in. The sizes, colors and spacing were measured from that export. Proxima Nova, Google Docs' font, can't be redistributed, so the text is set in [Figtree](https://github.com/google/fonts/tree/main/ofl/figtree) (SIL Open Font License; see `fonts/OFL.txt`). It's the closest open match by width, within about 3%.

| Path | Role |
|---|---|
| `render/main.go` | Converts Markdown to HTML, prints the PDF, checks the page count and makes the PNG |
| `render/style.css` | The styling, with all measurements in points |
| `render/page.html` | The page template |
