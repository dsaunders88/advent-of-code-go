package utils

import (
	"fmt"
	"os"
	"path"
	"strings"
	"text/template"
)

const (
	TEMPLATE_MAIN string = "templates/main.go"
	TEMPLATE_TEST string = "templates/main_test.go"
)

// Fields passed to template file
type DayTemplate struct {
	Name string
	Year string
}

func (d *DayTemplate) DirPath(wd *string) string {
	return path.Join(*wd, d.Year, d.Name)
}

// Create a directory and associated files for each day. Go templates are located in
// `/templates` and use template variables for the `text/template` package to parse.
// Also adds to blank text files for inputs.
func ScaffoldDayTemplates(year, day int) error {
	templates := []string{TEMPLATE_MAIN} // removed test template
	inputs := []string{"input.txt", "input-test.txt"}

	wd, err := os.Getwd()
	if err != nil {
		return err
	}

	dayPadded := fmt.Sprintf("%d", day)
	if day < 9 {
		dayPadded = fmt.Sprintf("0%d", day)
	}
	currentDay := DayTemplate{dayPadded, fmt.Sprintf("%d", year)}

	// get/create new day folder
	err = os.Mkdir(currentDay.DirPath(&wd), 0755)
	if err != nil && !os.IsExist(err) {
		return err
	} else if os.IsExist(err) {
		fmt.Printf("directory already exists: %s\n", err)
	}

	// create go templates
	for _, t := range templates {
		// get template data
		data, err := os.ReadFile(path.Join(wd, t))
		if err != nil {
			return err
		}

		// parse template data
		templ, err := template.New("day").Parse(string(data))
		if err != nil {
			return err
		}

		// get new file name from path parts of template filename, i.e. `main.go`
		pathParts := strings.Split(t, "/")
		filename := pathParts[len(pathParts)-1]
		writePath := path.Join(currentDay.DirPath(&wd), filename)

		err = writeTemplateFile(templ, &currentDay, writePath)
		if err != nil {
			return err
		}
	}

	// create empty text files for inputs
	for _, i := range inputs {
		writePath := path.Join(currentDay.DirPath(&wd), i)
		err := writeInputFile(writePath)
		if err != nil {
			return err
		}
	}

	return nil
}

// Extract separate function to write so we don't defer inside a loop.
func writeTemplateFile(template *template.Template, day *DayTemplate, path string) error {
	// create/write file: flags = create unless file already exists, then error
	// give exec permissions for cli to run
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("file %s already exists", path)
		} else {
			return err
		}
	}

	defer file.Close()

	// execute template with writer (`file`) and template data (`currentDay`)
	err = template.Execute(file, *day)
	if err != nil {
		return err
	}
	fmt.Printf("main template file written to %s\n", path)

	return nil
}

// Extract separate function to write so we don't defer inside a loop.
func writeInputFile(path string) error {
	txt, err := os.Create(path)
	if err != nil {
		return err
	}

	defer txt.Close()
	txt.Write(nil)

	return nil
}
