# ./tests/test_playground.py
import json
from django.test import TestCase, Client
from django.urls import reverse
from taiga.playground.models import Policy
from taiga.playground.serializers import PolicySerializer

class PolicyEditorTests(TestCase):

    def setUp(self):
        """Set up test client and mock data."""
        self.client = Client()
        self.policy_editor_url = reverse('policy_editor')
        self.policy_api_url = reverse('policy_api')

        # Ensure the default policy key exists for mock storage
        from taiga.playground.views import mock_policies_db, current_policy_key
        if current_policy_key not in mock_policies_db:
            mock_policies_db[current_policy_key] = []

    def test_policy_editor_view_loads_page(self):
        """
        Test that the policy editor page loads successfully.
        """
        response = self.client.get(self.policy_editor_url)
        self.assertEqual(response.status_code, 200)
        self.assertTemplateUsed(response, 'policy_visual_editor.html')
        # Check if CSRF token is present in the response
        self.assertContains(response, 'csrf_token')

    def test_policy_api_save_and_load(self):
        """
        Test saving a policy via POST and then loading it via GET.
        """
        # Data representing a policy structure
        sample_policy_data = {
            "policies": [
                {
                    "id": "element-101",
                    "type": "subject",
                    "properties": {"type": "user", "id": "test_user"}
                },
                {
                    "id": "element-102",
                    "type": "resource",
                    "properties": {"type": "document", "id": "report.pdf"}
                },
                {
                    "id": "element-103",
                    "type": "action",
                    "properties": {"name": "read"}
                }
            ]
        }

        # --- Test Save Policy (POST) ---
        # Get CSRF token for the POST request
        csrf_response = self.client.get(self.policy_editor_url) # Need to hit a page that sets cookie
        csrf_token = csrf_response.cookies.get('csrftoken', '').value

        post_response = self.client.post(
            self.policy_api_url,
            json.dumps(sample_policy_data),
            content_type='application/json',
            HTTP_X_CSRFTOKEN=csrf_token
        )
        self.assertEqual(post_response.status_code, 200)
        self.assertJSONEqual(post_response.content, {"message": "Policy saved successfully."})

        # --- Test Load Policy (GET) ---
        get_response = self.client.get(self.policy_api_url, HTTP_X_CSRFTOKEN=csrf_token)
        self.assertEqual(get_response.status_code, 200)
        
        # Parse the JSON response
        response_data = json.loads(get_response.content)
        self.assertIn('policies', response_data)
        loaded_policies = response_data['policies']
        
        # Assert that the loaded policy matches the saved one
        self.assertEqual(len(loaded_policies), len(sample_policy_data['policies']))
        # Simple check for one of the elements
        self.assertEqual(loaded_policies[0]['type'], 'subject')
        self.assertEqual(loaded_policies[0]['properties']['id'], 'test_user')
        self.assertEqual(loaded_policies[1]['type'], 'resource')
        self.assertEqual(loaded_policies[1]['properties']['id'], 'report.pdf')


    def test_policy_api_save_invalid_data(self):
        """
        Test that saving policy with invalid data format returns an error.
        """
        # Data with missing 'policies' key
        invalid_data = {"not_policies": []}
        csrf_response = self.client.get(self.policy_editor_url)
        csrf_token = csrf_response.cookies.get('csrftoken', '').value

        response = self.client.post(
            self.policy_api_url,
            json.dumps(invalid_data),
            content_type='application/json',
            HTTP_X_CSRFTOKEN=csrf_token
        )
        self.assertEqual(response.status_code, 400)
        self.assertJSONEqual(response.content, {"error": "Invalid data format."})

    def test_policy_api_load_no_policies(self):
        """
        Test loading when no policies are stored.
        """
        # Temporarily clear mock storage for this test
        from taiga.playground.views import mock_policies_db, current_policy_key
        original_policies = mock_policies_db.get(current_policy_key, [])
        mock_policies_db[current_policy_key] = []

        response = self.client.get(self.policy_api_url)
        self.assertEqual(response.status_code, 200)
        response_data = json.loads(response.content)
        self.assertIn('policies', response_data)
        self.assertEqual(response_data['policies'], []) # Expect an empty list

        # Restore original policies
        mock_policies_db[current_policy_key] = original_policies
