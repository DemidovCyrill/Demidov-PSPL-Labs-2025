from operator import itemgetter
#Демидов Кирилл Андреевич

class Document:
    def __init__(self, id, name, size, section_id):
        self.id = id
        self.name = name
        self.size = size
        self.section_id = section_id

class Section:
    def __init__(self, id, name):
        self.id = id
        self.name = name

class DocumentSection:
    def __init__(self, section_id, document_id):
        self.section_id = section_id
        self.document_id = document_id

sections = [
    Section(1, 'Административные документы'),
    Section(2, 'Финансовые отчеты'),
    Section(3, 'Техническая документация'),
    Section(4, 'Проектные документы'),
    Section(5, 'Кадровые документы'),
]

documents = [
    Document(1, 'Приказ о назначении', 2.5, 1),
    Document(2, 'Штатное расписание', 3.1, 1),
    Document(3, 'Годовой отчет', 15.7, 2),
    Document(4, 'Бухгалтерский баланс', 8.3, 2),
    Document(5, 'Техническое задание', 5.2, 3),
    Document(6, 'Руководство пользователя', 12.8, 3),
    Document(7, 'Проектный план', 7.6, 4),
    Document(8, 'Иванов отчет', 4.2, 2),
    Document(9, 'Петров договор', 6.1, 1),
]

documents_sections = [
    DocumentSection(1, 1),
    DocumentSection(1, 2),
    DocumentSection(1, 9),
    DocumentSection(2, 3),
    DocumentSection(2, 4),
    DocumentSection(2, 8),
    DocumentSection(3, 5),
    DocumentSection(3, 6),
    DocumentSection(4, 7),
    DocumentSection(5, 1),
    DocumentSection(5, 9),
]

def main():
    one_to_many = [(d.name, d.size, s.name)
                   for s in sections
                   for d in documents
                   if d.section_id == s.id]

    many_to_many_temp = [(s.name, ds.section_id, ds.document_id)
                         for s in sections
                         for ds in documents_sections
                         if s.id == ds.section_id]

    many_to_many = [(d.name, d.size, section_name)
                    for section_name, section_id, document_id in many_to_many_temp
                    for d in documents if d.id == document_id]

    print('Задание Б1')
    print('Список всех связанных документов и разделов, отсортированный по документам:')
    res1 = sorted(one_to_many, key=itemgetter(0))
    for item in res1:
        print(f'  {item[0]} - {item[2]} ({item[1]} МБ)')

    print('\nЗадание Б2')
    print('Список разделов с количеством документов в каждом разделе, отсортированный по количеству документов:')
    res2_unsorted = []
    for s in sections:
        s_documents = list(filter(lambda i: i[2] == s.name, one_to_many))
        if len(s_documents) > 0:
            res2_unsorted.append((s.name, len(s_documents)))

    res2 = sorted(res2_unsorted, key=itemgetter(1))
    for item in res2:
        print(f'  {item[0]}: {item[1]} документов')

    print('\nЗадание Б3')
    print('Список всех документов, у которых название заканчивается на "ов", и названия их разделов:')
    res3 = []
    for document_name, size, section_name in many_to_many:
        if document_name.endswith('ов'):
            res3.append((document_name, section_name))

    if res3:
        for item in res3:
            print(f'  {item[0]} - {item[1]}')
    else:
        print('  Документов с названием, оканчивающимся на "ов", не найдено')

if __name__ == '__main__':
    main()
