import sys

#применение процедурной парадигмы
if __name__ == "__main__":
    try:
        if len(sys.argv) != 4:
            if len(sys.argv) > 4:
                raise ValueError("Слишком много коэффициентов. Введите только 3")
            else:
                raise ValueError("Слишком мало коэффициентов. Введите 3 коэффициента")
        try:
            a, b, c = map(float, sys.argv[1:])
            if a == 0:
                raise ValueError('Первый коэффициент не должен равняться нулю!!!')
        except ValueError:
            raise ValueError("Недопустимый тип коэффициентов, должны быть только float")
    except ValueError as e:
        print(str(e))
    except Exception:
        print('Некорректные вводимые данные')
    else:
        z = '-+'
        print(f'{a:g}x^4 {z[int(b >= 0)]} {abs(b):g}x^2 {z[int(c >= 0)]} {abs(c):g} = 0')
        D = b**2 - 4 * a * c
        if D < 0:
            print('Не имеет решений')
        else:
            print(f'x = ±{abs((-b + D**0.5) / (2 * a)):g}')
            if D != 0:
                print(f'x = ±{abs((-b - D**0.5) / (2 * a)):g}')