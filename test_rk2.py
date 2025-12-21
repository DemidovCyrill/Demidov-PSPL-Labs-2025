import unittest
import rk1_refactored as rk


class TestRK2(unittest.TestCase):
    def test_task_b1_sorted_by_document_name(self):
        res = rk.task_b1()
        doc_names = [item[0] for item in res]
        self.assertEqual(doc_names, sorted(doc_names))

    def test_task_b2_section_counts(self):
        res = rk.task_b2()
        self.assertTrue(len(res) > 0)
        max_count = max(count for _, count in res)
        self.assertGreaterEqual(max_count, 2)

    def test_task_b3_documents_ending_with_ov(self):
        res = rk.task_b3()
        for doc_name, section_name in res:
            self.assertTrue(doc_name.endswith('ов'))
            self.assertIsInstance(section_name, str)


if __name__ == '__main__':
    unittest.main()
