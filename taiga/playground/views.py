# ./taiga/playground/views.py
from django.shortcuts import render
from django.http import JsonResponse, HttpResponse
from django.views import View
from django.middleware.csrf import get_token
import json

# Mock data storage for policies
# In a real application, this would interact with the database via models
mock_policies_db = {
    "default_policy": [
        {
            "id": "element-1", "type": "subject", "properties": {"type": "user", "id": "admin"}
        },
        {
            "id": "element-2", "type": "resource", "properties": {"type": "project", "id": "taiga-project"}
        },
        {
            "id": "element-3", "type": "action", "properties": {"name": "view"}
        }
    ]
}
current_policy_key = "default_policy"


def policy_editor_view(request):
    """
    Serves the main HTML page for the policy visual editor.
    """
    # Ensure CSRF token is available for frontend JS
    csrf_token = get_token(request)
    response = render(request, 'policy_visual_editor.html')
    response.set_cookie('csrftoken', csrf_token)
    return response

class PolicyAPIView(View):
    """
    API view to handle GET (load) and POST (save) requests for policies.
    """
    def get(self, request, *args, **kwargs):
        """
        Loads policies from mock storage.
        """
        policies_data = mock_policies_db.get(current_policy_key, [])
        return JsonResponse({"policies": policies_data})

    def post(self, request, *args, **kwargs):
        """
        Saves policies to mock storage.
        """
        try:
            data = json.loads(request.body)
            if 'policies' in data and isinstance(data['policies'], list):
                mock_policies_db[current_policy_key] = data['policies']
                return JsonResponse({"message": "Policy saved successfully."})
            else:
                return JsonResponse({"error": "Invalid data format."}, status=400)
        except json.JSONDecodeError:
            return JsonResponse({"error": "Invalid JSON."}, status=400)
        except Exception as e:
            return JsonResponse({"error": str(e)}, status=500)

