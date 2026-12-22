package apperrors
import ( 
	"fmt"
	"strings")

type IsRequired struct {
	Fields []string
}

func (e *IsRequired) Error() string {

	if len(e.Fields) > 1 {
		fields := make([]string, len(e.Fields))
		for ix, field := range e.Fields {
			fields[ix] = fmt.Sprintf("%q", field)
		}
		return fmt.Sprintf("Поля %s обязательны для заполнения", strings.Join(fields, ", "))
	}

	return fmt.Sprintf("Поле %q обязательно для заполнения", e.Fields[0])

}

func (e *IsRequired) AddField(name string) {
	e.Fields = append(e.Fields, name)
}

func (e *IsRequired) HasError() bool {
	return len(e.Fields) > 0
}

type IncorrectFormat struct {
    Field string
}

func (e *IncorrectFormat) Error() string {
    return fmt.Sprintf("Поле %q имеет некорректный формат", e.Field)
}

type ZeroHours struct {
    Field string
}

func (e *ZeroHours) Error() string {
    return fmt.Sprintf("Значение %s не может быть нулём", e.Field)
}
