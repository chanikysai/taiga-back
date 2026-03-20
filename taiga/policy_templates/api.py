# taiga/policy_templates/api.py

from rest_framework.response import Response
from rest_framework.views import APIView

from taiga.policy_templates.policy_templates import RBAC_TEMPLATES, ABAC_TEMPLATES

class PolicyTemplatesListView(APIView):
    """
    API endpoint to retrieve predefined policy templates.
    """
    permission_classes = []  # Publicly accessible

    def get(self, request, *args, **kwargs):
        """
        Returns a list of available RBAC and ABAC templates.
        """
        data = {
            "rbac_templates": RBAC_TEMPLATES,
            "abac_templates": ABAC_TEMPLATES,
        }
        return Response(data)

