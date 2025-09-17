package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// config содержит параметры конфигурации для утилиты cut.
type config struct {
	fields    []int  // Номера полей (колонок) для вывода.
	delimiter string // Разделитель полей.
	separated bool   // Флаг, указывающий, нужно ли выводить только строки, содержащие разделитель.
}

// parseFields разбирает строку с номерами полей (например, "1,3-5") в слайс целых чисел.
func parseFields(fieldsStr string) ([]int, error) {
	var fields []int
	if fieldsStr == "" { // Если строка пустая, возвращаем пустой слайс без ошибки.
		return fields, nil
	}
	parts := strings.Split(fieldsStr, ",") // Разделяем строку по запятым.
	for _, part := range parts {
		part = strings.TrimSpace(part) // Удаляем пробелы.
		if part == "" {                // Пропускаем пустые части, которые могут возникнуть из-за "1,,3"
			continue
		}
		if strings.Contains(part, "-") { // Если часть содержит дефис, это диапазон.
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				return nil, fmt.Errorf("invalid field range: %s", part)
			}
			start, err := strconv.Atoi(strings.TrimSpace(rangeParts[0])) // Начало диапазона.
			if err != nil {
				return nil, fmt.Errorf("invalid start of range: %s", rangeParts[0])
			}
			end, err := strconv.Atoi(strings.TrimSpace(rangeParts[1])) // Конец диапазона.
			if err != nil {
				return nil, fmt.Errorf("invalid end of range: %s", rangeParts[1])
			}
			if start <= 0 || end <= 0 {
				return nil, fmt.Errorf("field numbers must be positive: %s", part)
			}
			if start > end {
				return nil, fmt.Errorf("start of range cannot be greater than end: %s", part)
			}
			for i := start; i <= end; i++ {
				fields = append(fields, i) // Добавляем все числа из диапазона.
			}
		} else { // Иначе это отдельный номер поля.
			field, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("invalid field number: %s", part)
			}
			if field <= 0 {
				return nil, fmt.Errorf("field numbers must be positive: %s", part)
			}
			fields = append(fields, field) // Добавляем отдельное поле.
		}
	}
	return fields, nil
}

// run обрабатывает входные данные согласно заданной конфигурации и записывает результат в выходные данные.
func run(cfg config, input io.Reader, output io.Writer) error {
	// Создаем сканер для чтения строк.
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		// Считываем текущую строку.
		line := scanner.Text()

		// Если установлен флаг -s и строка не содержит разделитель, пропускаем ее.
		if cfg.separated && !strings.Contains(line, cfg.delimiter) {
			continue
		}

		// Разбиваем строку по разделителю.
		parts := strings.Split(line, cfg.delimiter)

		var resultParts []string
		// Проходим по всем запрошенным полям.
		for _, f := range cfg.fields {
			// Проверяем, что номер поля находится в допустимых границах.
			if f > 0 && f <= len(parts) {
				// Добавляем поле в результат (f-1, так как индексы начинаются с 0).
				resultParts = append(resultParts, parts[f-1])
			}
		}

		// Выводим результат.
		if len(cfg.fields) > 0 { // Если поля указаны
			if len(resultParts) > 0 {
				if _, err := fmt.Fprintln(output, strings.Join(resultParts, cfg.delimiter)); err != nil {
					return fmt.Errorf("error writing output: %w", err)
				}
			} else if strings.Contains(line, cfg.delimiter) { // Если поля указаны, но ни одно не найдено, и разделитель есть
				if _, err := fmt.Fprintln(output, ""); err != nil { // Выводим пустую строку
					return fmt.Errorf("error writing output: %w", err)
				}
			} else if !cfg.separated { // Если поля указаны, разделителя нет, и -s не установлен, выводим всю строку
				if _, err := fmt.Fprintln(output, line); err != nil {
					return fmt.Errorf("error writing output: %w", err)
				}
			}
		} else { // Если поля не указаны
			if !cfg.separated || strings.Contains(line, cfg.delimiter) { // Если -s не установлен, или установлен и разделитель есть
				if _, err := fmt.Fprintln(output, line); err != nil {
					return fmt.Errorf("error writing output: %w", err)
				}
			}
		}
	}

	// Проверяем ошибки сканера.
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading input: %w", err)
	}
	return nil
}

// main является точкой входа в программу.
func main() {
	// Определяем флаги командной строки.
	fieldsStr := flag.String("f", "", "указание номеров полей (колонок), которые нужно вывести. Номера через запятую, можно диапазоны. Например: «-f 1,3-5» — вывести 1-й и с 3-го по 5-й столбцы.")
	delimiter := flag.String("d", "\t", "использовать другой разделитель (символ). По умолчанию разделитель — табуляция ('\\t').")
	separated := flag.Bool("s", false, "(separated) только строки, содержащие разделитель. Если флаг указан, то строки без разделителя игнорируются (не выводятся).")

	flag.Parse() // Парсим аргументы командной строки.

	// Создаем структуру конфигурации.
	cfg := config{
		delimiter: *delimiter,
		separated: *separated,
	}

	// Если флаг -f был указан, парсим поля.
	if *fieldsStr != "" {
		parsedFields, err := parseFields(*fieldsStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing fields: %v\n", err)
			os.Exit(1)
		}
		cfg.fields = parsedFields
	}

	// Запускаем основную логику обработки.
	if err := run(cfg, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
