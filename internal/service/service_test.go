package service

import (
	"testing"
)

func TestConvertString(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		// Текст -> Азбука Морзе
		{
			name:  "текст в морзе: русское слово заглавными",
			input: "ПРИВЕТ",
			want:  ".--. .-. .. .-- . -",
		},
		{
			name:  "текст в морзе: русское слово строчными",
			input: "привет",
			want:  ".--. .-. .. .-- . -",
		},
		{
			name:  "текст в морзе: цифры",
			input: "123",
			want:  ".---- ..--- ...--",
		},
		{
			name:  "текст в морзе: символы",
			input: "/?",
			want:  "-..-. ..--..",
		},
		{
			name:  "текст в морзе: смесь русских букв и цифр",
			input: "А1",
			want:  ".- .----",
		},
		{
			name:  "морзе в текст: одна русская буква",
			input: ".-",
			want:  "А",
		},
		{
			name:  "морзе в текст: русское слово",
			input: ".- -...",
			want:  "АБ",
		},
		{
			name:  "морзе в текст: цифры",
			input: "----- .---- ..---",
			want:  "012",
		},
		{
			name:  "морзе в текст: только пробелы",
			input: "   ",
			want:  " ",
		},
		{
			name:  "морзе в текст: пустая строка",
			input: "",
			want:  "",
		},
		{
			name:  "морзе в текст: пробелы в начале и конце",
			input: " .- ",
			want:  "А",
		},
		{
			name:  "смешанный: содержит точку и букву -> рассматривать как текст",
			input: ".А",
			want:  "...... .-",
		},
		{
			name:  "смешанный: содержит тире и цифру -> рассматривать как текст",
			input: "-3",
			want:  "-....- ...--",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ConvertString(tt.input)
			if got != tt.want {
				t.Errorf("ConvertString(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
