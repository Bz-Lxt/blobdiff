package httpapi

import "errors"

// errText flattens an error into a display string, treating nil as ok.
func errText(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}

// joinErrors folds a slice of errors into one.
func joinErrors(errs []error) error {
	var msg string
	for _, e := range errs {
		if e == nil {
			continue
		}
		if msg != "" {
			msg += "; "
		}
		msg += e.Error()
	}
	if msg == "" {
		return nil
	}
	return errors.New(msg)
}

// isClientError reports whether a status code belongs to the 4xx family.
func isClientError(code int) bool { return code >= 400 && code < 500 }

// isServerError reports whether a status code belongs to the 5xx family.
func isServerError(code int) bool { return code >= 500 }

// methodText returns a human label for an HTTP method.
func methodText(m string) string {
	switch m {
	case "GET":
		return "读取"
	case "POST":
		return "提交"
	case "DELETE":
		return "删除"
	default:
		return m
	}
}
