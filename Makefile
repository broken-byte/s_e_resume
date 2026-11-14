# resume.md -> se_resume.html, se_resume.pdf, se_resume.png
# The build fails if the PDF runs past one page.

.PHONY: all html

all:
	go run ./render

html:
	go run ./render -html-only
