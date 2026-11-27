package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"time"
)

type CheckResult string

const (
	StatusSuccess CheckResult = "SUCCESS"
	StatusSlow    CheckResult = "SLOW"
	StatusFailure CheckResult = "FAILURE"
)

type ErrorCause string

const (
	CauseTimeout              ErrorCause = "TIMEOUT"
	CauseDNS                  ErrorCause = "DNS_ERROR"
	CauseConnectionRefused    ErrorCause = "CONNECTION_REFUSED"
	CauseCertificate          ErrorCause = "CERTIFICATE_ERROR"
	CauseNetwork              ErrorCause = "NETWORK_ERROR"
	CauseUnknown              ErrorCause = "UNKNOWN_ERROR"
	CauseUnexpectedStatusCode ErrorCause = "UNEXPECTED_STATUS_CODE"
)

type Result struct {
	URL           string        // URL для проверки
	CheckDate     time.Time     // Время-дата проверки
	ResultOfCheck CheckResult   // ENUM: Результат проверки, может быть SUCCESS, SLOW (Status code between 200 and 400 and TimeTaken > параметр), FAILURE
	StatusCode    int           // HTTP статус код ответа
	TimeTaken     time.Duration // Время выполнения запроса
	ErrorMessage  string        // Сообщение об ошибке, если есть
	ErrorCause    ErrorCause    // ENUM: Причина ошибки, если есть
}

func main() {

	url := "https://www.google.com"                   // потом сделаем через переменную которая будет браться из конфигурационного файла
	var timeout time.Duration = 5 * time.Second       // потом сделаем через переменную которая будет браться из конфигурационного файла
	var slowThreshold time.Duration = 2 * time.Second // потом сделаем через переменную которая будет браться из конфигурационного файла
	resultStruct := checkUrl(url, slowThreshold, timeout)

	

	fmt.Printf("%+v\n", resultStruct)
}

func checkUrl(url string, slowThreshold time.Duration, timeout time.Duration) Result {
	var result Result

	result.URL = url
	result.CheckDate = time.Now()
	start := time.Now()
	client := &http.Client{
		Timeout: timeout,
	}
	resp, err := client.Get(url)
	elapsed := time.Since(start)
	result.TimeTaken = elapsed
	if err != nil {
		var netTimeoutError net.Error // Проверка на таймаут
		if errors.As(err, &netTimeoutError) && netTimeoutError.Timeout() {

			result.ErrorMessage = err.Error()
			result.ErrorCause = CauseTimeout
			result.ResultOfCheck = StatusFailure

			return result
		}

		var netDNSError *net.DNSError // Проверка на DNS
		if errors.As(err, &netDNSError) {

			result.ErrorMessage = err.Error()
			result.ErrorCause = CauseDNS
			result.ResultOfCheck = StatusFailure

			return result
		}

		var netTLSError *tls.CertificateVerificationError // Проверка на сертификат
		if errors.As(err, &netTLSError) {

			result.ErrorMessage = err.Error()
			result.ErrorCause = CauseCertificate
			result.ResultOfCheck = StatusFailure

			return result
		}

		if errors.Is(err, syscall.ECONNREFUSED) { // Проверка на подключение

			result.ErrorMessage = err.Error()
			result.ErrorCause = CauseConnectionRefused
			result.ResultOfCheck = StatusFailure

			return result
		}

		var netOpErr *net.OpError // Прочие сетевые ошибки
		if errors.As(err, &netOpErr) {

			result.ErrorMessage = err.Error()
			result.ErrorCause = CauseNetwork
			result.ResultOfCheck = StatusFailure

			return result
		}

		result.ErrorMessage = err.Error()
		result.ErrorCause = CauseUnknown
		result.ResultOfCheck = StatusFailure

		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode

	result.ResultOfCheck = checkStatusCode(result.StatusCode)

	switch {
	case result.ResultOfCheck == StatusFailure:
		result.ErrorCause = CauseUnexpectedStatusCode
		result.ErrorMessage = fmt.Sprintf("Unexpected status code: %d", result.StatusCode)
	case elapsed > slowThreshold:
		result.ResultOfCheck = StatusSlow
	}
	return result
}

func checkStatusCode(statusCode int) CheckResult {
	switch {
	case statusCode >= 200 && statusCode < 400:
		return StatusSuccess
	default:
		return StatusFailure
	}
}
