package service

import (
    "strings"
    "unicode"

    "github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(s string) bool {
    // Если строка пустая - это не код Морзе
    if s == "" {
        return false
    }

    for _, r := range s {
        if r != '.' && r != '-' && r != ' ' && r != '\n' && r != '\t' && r != '\r' {
            
            if unicode.IsLetter(r) || unicode.IsDigit(r) {
                return false
            }
            
            if r >= 'А' && r <= 'Я' || r >= 'а' && r <= 'я' {
                return false
            }
        }
    }
    return strings.ContainsAny(s, ".-")
}

// AutoDetectAndConvert определяет тип контента и конвертирует его
func AutoDetectAndConvert(content string) (string, error) {
    if content == "" {
        return "", nil
    }
    
    if isMorse(content) {
        // Если код Морзе - конвертируем в текст
        return morse.ToText(content), nil
    } else {
        // Если текст - конвертируем в код Морзе
        return morse.ToMorse(content), nil
    }
}