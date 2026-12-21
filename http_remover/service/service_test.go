package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 1. Тестируем логику маскирования URL на разных входных строках
func TestService_cryptHttp(t *testing.T) {
	svc := Service{}

	cases := []struct {
		name string
		msg  string
		want string
	}{
		{
			name: "одна ссылка в середине текста",
			msg:  "check http://example.com please",
			want: "check http://*********** please",
		},
		{
			name: "ссылка в конце строки",
			msg:  "site: http://test.org",
			want: "site: http://********",
		},
		{
			name: "несколько ссылок в одной строке",
			msg:  "a http://one.ru b http://two.com c",
			want: "a http://****** b http://******* c",
		},
		{
			name: "строка без ссылок",
			msg:  "just plain text without links",
			want: "just plain text without links",
		},
		{
			name: "неполный префикс в конце строки",
			msg:  "almost http:",
			want: "almost http:",
		},
		{
			name: "пустая строка",
			msg:  "",
			want: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svc.cryptHttp(tc.msg)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

// 2. Тестируем сценарии работы метода Run(ctx) с моками
func TestService_Run(t *testing.T) {
	t.Run("успешный сценарий: прочитал, замаскировал, передал в presenter", func(t *testing.T) {
		mockProd := NewMockProducer(t)
		mockPres := NewMockPresenter(t)

		input := []string{
			"hello http://site.com world",
			"no links here",
		}
		expected := []string{
			"hello http://******** world",
			"no links here",
		}

		mockProd.On("produce").Return(input, nil).Once()
		mockPres.On("present", expected).Return(nil).Once()

		svc := NewService(mockProd, mockPres)
		err := svc.Run(context.Background())

		require.NoError(t, err)
	})

	t.Run("многопоточная обработка (>10 элементов) сохраняет порядок", func(t *testing.T) {
		mockProd := NewMockProducer(t)
		mockPres := NewMockPresenter(t)

		const count = 50
		input := make([]string, count)
		expected := make([]string, count)
		for i := 0; i < count; i++ {
			input[i] = fmt.Sprintf("item %d: http://example.com", i)
			expected[i] = fmt.Sprintf("item %d: http://***********", i)
		}

		mockProd.On("produce").Return(input, nil).Once()
		mockPres.On("present", expected).Return(nil).Once()

		svc := NewService(mockProd, mockPres)
		err := svc.Run(context.Background())

		require.NoError(t, err)
	})

	t.Run("отмена контекста прерывает работу и возвращает ошибку", func(t *testing.T) {
		mockProd := NewMockProducer(t)
		mockPres := NewMockPresenter(t)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		mockProd.On("produce").Return([]string{"http://site.com", "http://test.org"}, nil).Once()

		svc := NewService(mockProd, mockPres)
		err := svc.Run(ctx)

		require.ErrorIs(t, err, context.Canceled)
	})

	t.Run("ошибка в producer: presenter не должен вызываться", func(t *testing.T) {
		mockProd := NewMockProducer(t)
		mockPres := NewMockPresenter(t)

		prodErr := errors.New("read failed")
		mockProd.On("produce").Return(nil, prodErr).Once()

		svc := NewService(mockProd, mockPres)
		err := svc.Run(context.Background())

		require.ErrorIs(t, err, prodErr)
	})

	t.Run("ошибка в presenter: возвращается ошибка", func(t *testing.T) {
		mockProd := NewMockProducer(t)
		mockPres := NewMockPresenter(t)

		presErr := errors.New("write failed")
		mockProd.On("produce").Return([]string{"http://abc.ru"}, nil).Once()
		mockPres.On("present", []string{"http://******"}).Return(presErr).Once()

		svc := NewService(mockProd, mockPres)
		err := svc.Run(context.Background())

		require.ErrorIs(t, err, presErr)
	})
}
