//service. В этом пакете вам нужно будет реализовать функцию, которая будет автоматически определять, в каком виде (текст или код Морзе) вы получили данные из файла.

/*
В этом пакете вы реализуете функцию автоматического определения кода Морзе или обычного текста из переданной строки. Если передан обычный текст, функция должна переконвертировать его в код Морзе и вернуть; и наоборот — если был передан код Морзе, функция должна переконвертировать его в обычный текст и вернуть.

Не забудьте обработать ошибки и вернуть их.
*/
package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isTextIsMorseStr(s string) bool {
	f := func(r rune) bool {
		return r == '.' || r == '-'
	}
	return strings.ContainsFunc(s, f)
}

func MorseConvert(s string) (string, error) {
	if s == "" {
		return "", fmt.Errorf("для преобразования была отправлена пустая строка")
	}

	if isTextIsMorseStr(s) {
		return morse.ToText(s), nil
	} else {
		return morse.ToMorse(s), nil
	}
}
