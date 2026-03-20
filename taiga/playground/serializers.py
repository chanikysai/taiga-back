# ./taiga/playground/serializers.py
from rest_framework import serializers
from .models import Policy

class PolicySerializer(serializers.ModelSerializer):
    class Meta:
        model = Policy
        fields = ['id', 'name', 'policy_data', 'created_at', 'updated_at']
        read_only_fields = ['created_at', 'updated_at']

