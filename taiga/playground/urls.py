# ./taiga/playground/urls.py
from django.urls import path
from . import views

urlpatterns = [
    path('editor/', views.policy_editor_view, name='policy_editor'),
    path('api/policies/', views.PolicyAPIView.as_view(), name='policy_api'),
]
