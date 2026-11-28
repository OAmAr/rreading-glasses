package internal

import (
	"testing"

	"github.com/blampe/rreading-glasses/hardcover"
	"github.com/stretchr/testify/assert"
)

func TestBestHardcoverEditionPrefersEnglish(t *testing.T) {
	t.Parallel()

	const authorID, otherAuthor = 1, 2
	by := func(id int64) hardcover.Contributions {
		return hardcover.Contributions{Author: hardcover.ContributionsAuthorAuthors{AuthorInfo: hardcover.AuthorInfo{Id: id}}}
	}

	work := func() hardcover.DefaultEditions {
		return hardcover.DefaultEditions{
			Id:            100,
			Contributions: []hardcover.DefaultEditionsContributions{{Contributions: by(authorID)}},
		}
	}
	cover := func(id int64, code string, a int64) hardcover.DefaultEditionsDefault_cover_editionEditions {
		return hardcover.DefaultEditionsDefault_cover_editionEditions{Id: id,
			Language:      hardcover.DefaultEditionsDefault_cover_editionEditionsLanguageLanguages{Code3: code},
			Contributions: []hardcover.DefaultEditionsDefault_cover_editionEditionsContributions{{Contributions: by(a)}}}
	}
	ebook := func(id int64, code string, a int64) hardcover.DefaultEditionsDefault_ebook_editionEditions {
		return hardcover.DefaultEditionsDefault_ebook_editionEditions{Id: id,
			Language:      hardcover.DefaultEditionsDefault_ebook_editionEditionsLanguageLanguages{Code3: code},
			Contributions: []hardcover.DefaultEditionsDefault_ebook_editionEditionsContributions{{Contributions: by(a)}}}
	}
	english := func(id int64, a int64) []hardcover.DefaultEditionsEnglishEditions {
		return []hardcover.DefaultEditionsEnglishEditions{{Id: id,
			Contributions: []hardcover.DefaultEditionsEnglishEditionsContributions{{Contributions: by(a)}}}}
	}

	t.Run("English ebook over a foreign cover edition", func(t *testing.T) {
		// Murtagh: Hardcover's cover edition is Italian, its ebook edition English.
		w := work()
		w.Default_cover_edition = cover(10, "ita", authorID)
		w.Default_ebook_edition = ebook(20, "eng", authorID)
		assert.Equal(t, int64(20), bestHardcoverEdition(w, authorID))
	})

	t.Run("most-read English edition when every default is foreign", func(t *testing.T) {
		w := work()
		w.Default_cover_edition = cover(10, "cze", authorID)
		w.Default_ebook_edition = ebook(20, "cze", authorID)
		w.English = english(30, authorID)
		assert.Equal(t, int64(30), bestHardcoverEdition(w, authorID))
	})

	t.Run("English edition credited to someone else is skipped", func(t *testing.T) {
		w := work()
		w.Default_cover_edition = cover(10, "eng", authorID)
		w.Default_ebook_edition = ebook(20, "eng", otherAuthor)
		assert.Equal(t, int64(10), bestHardcoverEdition(w, authorID))
	})

	t.Run("no English edition: the cover edition, as before", func(t *testing.T) {
		w := work()
		w.Default_cover_edition = cover(10, "ita", authorID)
		w.Default_ebook_edition = ebook(20, "fra", authorID)
		assert.Equal(t, int64(10), bestHardcoverEdition(w, authorID))
	})

	t.Run("no languages known: the cover edition, as before", func(t *testing.T) {
		w := work()
		w.Default_cover_edition = cover(10, "", authorID)
		w.Default_ebook_edition = ebook(20, "", authorID)
		assert.Equal(t, int64(10), bestHardcoverEdition(w, authorID))
	})
}
