from operator import itemgetter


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


def build_one_to_many():
    return [
        (d.name, d.size, s.name)
        for s in sections
        for d in documents
        if d.section_id == s.id
    ]


def build_many_to_many():
    many_to_many_temp = [
        (s.name, ds.section_id, ds.document_id)
        for s in sections
        for ds in documents_sections
        if s.id == ds.section_id
    ]
    return [
        (d.name, d.size, section_name)
        for section_name, section_id, document_id in many_to_many_temp
        for d in documents
        if d.id == document_id
    ]


def task_b1():
    """
    Задание Б1:
    Список всех связанных документов и разделов, отсортированный по документам.
    Возвращает list[tuple[str, float, str]].
    """
    one_to_many = build_one_to_many()
    return sorted(one_to_many, key=itemgetter(0))


def task_b2():
    """
    Задание Б2:
    Список разделов с количеством документов в каждом разделе,
    отсортированный по количеству документов.
    Возвращает list[tuple[str, int]].
    """
    one_to_many = build_one_to_many()
    res_unsorted = []
    for s in sections:
        s_documents = list(filter(lambda i: i[2] == s.name, one_to_many))
        if len(s_documents) > 0:
            res_unsorted.append((s.name, len(s_documents)))
    return sorted(res_unsorted, key=itemgetter(1))


def task_b3():
    """
    Задание Б3:
    Список всех документов, у которых название заканчивается на 'ов',
    и названия их разделов.
    Возвращает list[tuple[str, str]].
    """
    many_to_many = build_many_to_many()
    res = []
    for document_name, size, section_name in many_to_many:
        if document_name.endswith('ов'):
            res.append((document_name, section_name))
    return res
