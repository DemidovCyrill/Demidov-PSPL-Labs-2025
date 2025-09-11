import sys

class Biquadrate():
    def __init__(self, *args):
        self.a = self.b = self.c = None
        try:
            if len(args) != 3:
                if len(args) > 3:
                    raise ValueError("Слишком много коэффициентов. Введите только 3")
                else:
                    raise ValueError("Слишком мало коэффициентов. Введите 3 коэффициента")
            a, b, c = args
            if a == 0:
                raise ValueError('Первый коэффициент не должен равняться нулю!!!')
            self.a = float(a)
            self.b = float(b)
            self.c = float(c)
        except Exception as err:
            print(err)

    def print(self):
        if self.a is None:
            return
        z = '-+'
        print(f'{self.a:g}x^4 {z[int(self.b >= 0)]} {abs(self.b):g}x^2 {z[int(self.c >= 0)]} {abs(self.c):g}  = 0')

    def roots(self):
        if self.a is None:
            return ''
        D = self.b ** 2 - 4 * self.a * self.c
        if D < 0:
            return 'Не имеет решений'
        res = f'x = ±{abs((-self.b + D ** 0.5) / (2 * self.a)):g}'
        if D != 0:
            res += f'\nx = ±{abs((-self.b - D ** 0.5) / (2 * self.a)):g}'
        return res

if __name__ == '__main__':
    a = Biquadrate(*sys.argv[1:])
    a.print()
    print(a.roots())