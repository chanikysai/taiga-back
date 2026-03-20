# ./taiga/playground/models.py
from django.db import models
from django.contrib.postgres.fields import JSONField # Use JSONField for storing structured policy data

class Policy(models.Model):
    name = models.CharField(max_length=255, unique=True)
    # Stores the policy as a JSON object, representing the structure designed in the editor
    # Example: {"subjects": [...], "resources": [...], "actions": [...], "conditions": [...]}
    policy_data = JSONField()
    created_at = models.DateTimeField(auto_now_add=True)
    updated_at = models.DateTimeField(auto_now=True)

    def __str__(self):
        return self.name

