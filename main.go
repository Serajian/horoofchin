// Command horoofchin finds the words hiding in a set of letters.
package main

import (
	"bufio"
	"flag"
	"io"
	"iter"
	"os"
	"strings"

	"github.com/Serajian/horoofchin/horoofchin"
	"github.com/Serajian/horoofchin/logger"
)

type config struct {
	min  int  // shortest word to report
	all  bool // every arrangement, not just dictionary words
	page int  // results per page
}

func main() {
	var cfg config
	flag.IntVar(&cfg.min, "min", 3, "کمینه‌ی طول کلمه")
	flag.BoolVar(&cfg.all, "all", false, "همه‌ی چیدمان‌ها، نه فقط کلمه‌های واژه‌نامه")
	flag.IntVar(&cfg.page, "page", 40, "تعداد نتیجه در هر صفحه")
	flag.Parse()

	if err := run(cfg, os.Stdin); err != nil {
		logger.Red(err)
		os.Exit(1)
	}
}

// run drives the prompt loop until stdin is exhausted or a blank line is
// entered. Entering another word starts over, which is what the old
// "press any key to reset" claimed to do but never did.
func run(cfg config, stdin io.Reader) error {
	if cfg.page < 1 {
		cfg.page = 40
	}
	if cfg.min < 1 {
		cfg.min = 1
	}

	input := bufio.NewScanner(stdin)
	logger.Blue("حروف‌چین")
	if cfg.all {
		logger.Yellow("حالت: همه‌ی چیدمان‌ها (بدون واژه‌نامه)")
	}

	for {
		logger.Yellow("\nحروف را وارد کن (خالی = خروج):")
		if !input.Scan() {
			return input.Err()
		}

		// Reading a whole line, rather than a whitespace-delimited token,
		// is what lets tiles be typed spaced out: "س ل ا م".
		letters := horoofchin.Letters(input.Text())
		if len(letters) == 0 {
			logger.Blue("خداحافظ")
			return nil
		}
		logger.Green(strings.Join(letters, " "))

		if err := show(cfg, letters, input); err != nil {
			return err
		}
	}
}

// show pages through the results for one rack.
func show(cfg config, letters []string, input *bufio.Scanner) error {
	next, stop, total, err := results(cfg, letters)
	if err != nil {
		return err
	}
	defer stop()

	possible := horoofchin.Count(letters, cfg.min, len(letters))
	if cfg.all {
		logger.Blue("%s چیدمان", persian(total))
	} else {
		logger.Blue("%s کلمه از %s چیدمان ممکن", persian(total), persian(possible))
	}
	if total == 0 {
		logger.Red("چیزی پیدا نشد")
		return nil
	}

	pages := (total + cfg.page - 1) / cfg.page
	for page := 1; page <= pages; page++ {
		logger.Red("\nصفحه‌ی %s از %s", persian(page), persian(pages))

		// Pull exactly one page. In -all mode the source is a generator, so
		// the arrangements past this page are never built.
		var row []string
		for i := 0; i < cfg.page; i++ {
			word, ok := next()
			if !ok {
				break
			}
			row = append(row, word)
			if len(row) == 8 {
				logger.Green("  " + strings.Join(row, "  "))
				row = row[:0]
			}
		}
		if len(row) > 0 {
			logger.Green("  " + strings.Join(row, "  "))
		}

		if page == pages {
			break
		}
		logger.Yellow("[Enter] صفحه‌ی بعد · [q] حروف تازه")
		if !input.Scan() || strings.TrimSpace(input.Text()) == "q" {
			return input.Err()
		}
	}
	return nil
}

// results yields the words for a rack, along with how many there are. The
// dictionary path returns a finite slice; the -all path returns a generator,
// so a ten-letter rack costs one page of work rather than 9.8M strings.
func results(cfg config, letters []string) (next func() (string, bool), stop func(), total int, err error) {
	if cfg.all {
		pull, stop := iter.Pull(horoofchin.Arrangements(letters, cfg.min, len(letters)))
		return pull, stop, horoofchin.Count(letters, cfg.min, len(letters)), nil
	}

	dict, err := horoofchin.Default()
	if err != nil {
		return nil, func() {}, 0, err
	}
	words := dict.Lookup(letters, cfg.min)
	i := 0
	return func() (string, bool) {
		if i >= len(words) {
			return "", false
		}
		i++
		return words[i-1], true
	}, func() {}, len(words), nil
}

// persian renders n with Persian digits and thousands separators.
func persian(n int) string {
	const digits = "۰۱۲۳۴۵۶۷۸۹"
	if n == 0 {
		return "۰"
	}
	var out []rune
	for i := 0; n > 0; i++ {
		if i > 0 && i%3 == 0 {
			out = append(out, '٬')
		}
		out = append(out, []rune(digits)[n%10])
		n /= 10
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}
