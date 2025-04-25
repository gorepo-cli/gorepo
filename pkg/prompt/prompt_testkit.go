package prompt

//import (
//	"gorepo-cli/pkg/logger"
//)
//
//type testkit struct {
//	responses []string
//	current   int
//}
//
//func NewTestkit(responses []string) *testkit {
//	return &testkit{
//		responses: responses,
//		current:   0,
//	}
//}
//
//func (t *testkit) Ask[T any](question, choices, defaultValue string, l logger.Methods, parser func(string) (T, error)) (T, error) {
//	if t.current >= len(t.responses) {
//		var zero T
//		return zero, nil
//	}
//	response := t.responses[t.current]
//	t.current++
//	return parser(response)
//}
//
//func (t *testkit) AskBool(question, choices, defaultValue string, l logger.Methods) (bool, error) {
//	return t.Ask[bool](question, choices, defaultValue, l, parseBool)
//}
//
//func (t *testkit) AskString(question, choices, defaultValue string, l logger.Methods) (string, error) {
//	return t.Ask[string](question, choices, defaultValue, l, parseString)
//}
//
//func (t *testkit) SingleSelect(question string, choices [][]string, l logger.Methods) (string, error) {
//	if t.current >= len(t.responses) {
//		return "", nil
//	}
//	response := t.responses[t.current]
//	t.current++
//	return response, nil
//}
