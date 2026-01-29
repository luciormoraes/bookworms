package main

import "testing"

var (
	handmaidsTale = Book{
		Author: "Margaret Atwood", Title: "The Handmaid's Tale",
	}
	oryxAndCrake = Book{
		Author: "Margaret Atwood", Title: "Oryx and Crake",
	}
	theBellJar = Book{
		Author: "Sylvia Plath", Title: "The Bell Jar",
	}
	janeEyre = Book{
		Author: "Charlotte Brontë", Title: "Jane Eyre",
	}
	uprooted = Book{
		Author: "Naomi Watts", Title: "Uprooted",
	}
	lordOfTheRings = Book{
		Author: "J.R.R. Tolkien", Title: "Lord of the rings",
	}
)

func Example_main() {
	main()
	// Output:
	// [{Fadi [{Margaret Atwood The Handmaid's Tale} {Sylvia Plath The Bell Jar}]} {Peggy [{Margaret Atwood Oryx and Crake} {Margaret Atwood The Handmaid's Tale} {Charlotte Brontë Jane Eyre}]} {Lucio [{J.R.R. Tolkien Lord of the rings} {Margaret Atwood The Handmaid's Tale} {Naomi Watts Uprooted}]}]
}

func TestLoadBookworms_Success(t *testing.T) {
	type testCase struct {
		bookwormsFile string
		want          []Bookworm
		wantErr       bool
	}

	tests := map[string]testCase{
		"file exists": {
			bookwormsFile: "testdata/bookworms.json",
			want: []Bookworm{
				{Name: "Fadi", Books: []Book{handmaidsTale, theBellJar}},
				{Name: "Peggy", Books: []Book{oryxAndCrake, handmaidsTale, janeEyre}},
				{Name: "Lucio", Books: []Book{lordOfTheRings, handmaidsTale, uprooted}},
			},
			wantErr: false,
		},
		"file doesn't exist": {
			bookwormsFile: "testdata/no_file_here.json",
			want:          nil,
			wantErr:       true,
		},
		"invalid JSON": {
			bookwormsFile: "testdata/invalid.json",
			want:          nil,
			wantErr:       true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := loadBookworms(tc.bookwormsFile)

			if err != nil && !tc.wantErr {
				t.Errorf("expected: %q, got: %q", tc.want, got)
			}
			if err == nil && tc.wantErr {
				t.Fatalf("expected no error %s, got none", err.Error())
			}
			if !equalBookworms(t, got, tc.want) {
				t.Fatalf("different result: got %v, expected %v", got, tc.want)
			}
		})

	}
}

func equalBookworms(t *testing.T, bookworms, target []Bookworm) bool {
	t.Helper()
	if len(bookworms) != len(target) {
		return false
	}
	for i := range bookworms {
		if bookworms[i].Name != target[i].Name {
			return false
		}
		if !equalBook(t, bookworms[i].Books, target[i].Books) {
			return false
		}
	}
	return true
}

func equalBook(t *testing.T, books, target []Book) bool {
	t.Helper()

	if len(books) != len(target) {
		return false
	}

	for i := range books {
		if books[i] != target[i] {
			return false
		}
	}
	return true
}
