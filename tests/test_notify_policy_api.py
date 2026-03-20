# -*- coding: utf-8 -*-
# This Source Code Form is subject to the terms of the Mozilla Public
# License, v. 2.0. If a copy of the MPL was not distributed with this
# file, You can obtain one at http://mozilla.org/MPL/2.0/.
#
# Copyright (c) 2021-present Kaleidos INC

from django.test import TestCase, Client
from django.urls import reverse
from django.utils import timezone
from django.contrib.auth import get_user_model
from rest_framework import status
import json
from unittest.mock import patch, MagicMock

from taiga.projects.models import Project
from taiga.projects.notifications.models import (
    NotifyPolicy, NotifyPolicyVersion, AuditLog, AuditLogAction, NotifyLevel
)
# Assuming these serializers are defined in taiga/projects/notifications/serializers.py
from taiga.projects.notifications.serializers import (
    NotifyPolicySerializer, NotifyPolicyVersionSerializer, AuditLogSerializer,
    NotifyPolicyVersionListSerializer, AuditLogListSerializer, RevertPolicyRequestSerializer
)

User = get_user_model()

class NotifyPolicyAPIEndpointTests(TestCase):

    def setUp(self):
        """Set up test data and client."""
        self.client = Client()
        self.user = User.objects.create_user(username='testuser', email='test@example.com', password='password')
        self.other_user = User.objects.create_user(username='otheruser', email='other@example.com', password='password')
        self.project = Project.objects.create(name='Test Project', slug='test-project', owner=self.user)

        # Mock timezone.now for predictable timestamps
        self.now = timezone.now()
        patcher = patch('django.utils.timezone.now', return_value=self.now)
        self.mock_now = patcher.start()
        self.addCleanup(patcher.stop)

        # Authenticate the user
        self.client.force_login(self.user)

        # Create an initial NotifyPolicy
        self.notify_policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=NotifyLevel.all,
            live_notify_level=NotifyLevel.involved,
            web_notify_level=True,
            modified_by=self.user,
            created_at=self.now,
            modified_at=self.now
        )
        self.notify_policy.refresh_from_db()
        self.initial_version = self.notify_policy.current_version
        self.initial_version_id = str(self.initial_version.version_id)
        self.initial_policy_pk = self.notify_policy.pk # Assuming NotifyPolicy has a PK like ID

        # URLs - These need to be dynamically generated based on the actual URLs configured in routers.py
        # We assume NotifyPolicyViewSet is registered at 'notify-policies'
        # Django REST framework default naming convention: <basename>-list, <basename>-detail, <basename>-<action>
        self.policy_list_url = reverse('notify-policies-list')
        self.policy_detail_url = reverse('notify-policies-detail', kwargs={'pk': self.initial_policy_pk})
        # Custom actions URLs
        self.policy_versions_url = reverse('notify-policies-versions-list', kwargs={'pk': self.initial_policy_pk})
        self.policy_version_detail_url = lambda version_id: reverse('notify-policies-versions-detail', kwargs={'pk': self.initial_policy_pk, 'version_id': version_id})
        self.policy_revert_url = reverse('notify-policies-revert', kwargs={'pk': self.initial_policy_pk})
        self.policy_audit_logs_url = reverse('notify-policies-audit-logs-list', kwargs={'pk': self.initial_policy_pk})

    def test_list_policies(self):
        """Test listing policies."""
        response = self.client.get(self.policy_list_url)
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        data = response.json()
        self.assertIn('results', data)
        self.assertEqual(len(data['results']), 1) # Should list the policy created in setUp
        policy_data = data['results'][0]
        self.assertEqual(policy_data['id'], self.initial_policy_pk)
        self.assertEqual(policy_data['project'], self.project.slug)
        self.assertEqual(policy_data['user'], self.user.username)
        self.assertEqual(policy_data['current_version_id'], self.initial_version_id)

    def test_retrieve_policy_current_version(self):
        """Test retrieving the current version of a policy."""
        response = self.client.get(self.policy_detail_url)
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        data = response.json()
        self.assertEqual(data['version_id'], self.initial_version_id)
        self.assertEqual(data['notify_level'], NotifyLevel.all)
        self.assertEqual(data['created_by'], self.user.username)
        self.assertIsNone(data['previous_version_id'])

    def test_create_policy(self):
        """Test creating a new policy."""
        new_policy_data = {
            'project': self.project.pk, # Expecting PK in request data
            'notify_level': NotifyLevel.none,
            'live_notify_level': NotifyLevel.involved,
            'web_notify_level': False,
        }
        response = self.client.post(self.policy_list_url, data=new_policy_data)
        self.assertEqual(response.status_code, status.HTTP_201_CREATED)
        data = response.json()

        # Check if the created policy has a current version and audit log
        created_policy = NotifyPolicy.objects.get(pk=data['id'])
        self.assertIsNotNone(created_policy.current_version)
        self.assertEqual(created_policy.current_version.notify_level, NotifyLevel.none)
        self.assertEqual(created_policy.current_version.created_by.username, self.user.username)
        self.assertEqual(AuditLog.objects.filter(action=AuditLogAction.CREATE).count(), 1)
        audit_log = AuditLog.objects.get(action=AuditLogAction.CREATE)
        self.assertEqual(audit_log.user, self.user)
        self.assertEqual(audit_log.policy_version.version_id, created_policy.current_version.version_id)

    def test_update_policy_creates_new_version_and_audit(self):
        """Test updating a policy creates a new version and audit log."""
        update_data = {
            'notify_level': NotifyLevel.none,
            'web_notify_level': False,
        }
        response = self.client.patch(self.policy_detail_url, data=update_data)
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        data = response.json()

        # Check if response contains the new version details
        self.assertNotEqual(data['version_id'], self.initial_version_id)
        self.assertEqual(data['notify_level'], NotifyLevel.none)
        self.assertEqual(data['web_notify_level'], False)
        self.assertEqual(data['created_by'], self.user.username)

        # Verify model state after update
        self.notify_policy.refresh_from_db()
        self.assertNotEqual(self.notify_policy.current_version.version_id, self.initial_version_id)
        self.assertEqual(self.notify_policy.current_version.notify_level, NotifyLevel.none)
        self.assertEqual(self.notify_policy.current_version.created_by, self.user)
        self.assertEqual(AuditLog.objects.filter(action=AuditLogAction.UPDATE).count(), 1)
        audit_log = AuditLog.objects.get(action=AuditLogAction.UPDATE)
        self.assertEqual(audit_log.user, self.user)
        self.assertEqual(audit_log.policy_version.version_id, self.notify_policy.current_version.version_id)

    def test_list_policy_versions(self):
        """Test listing all versions of a policy."""
        # Create a second version first
        new_now_v2 = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now_v2):
            self.notify_policy.notify_level = NotifyLevel.none
            self.notify_policy.modified_by = self.user
            self.notify_policy.save()
        self.notify_policy.refresh_from_db()
        v2 = self.notify_policy.current_version

        response = self.client.get(self.policy_versions_url)
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        data = response.json()
        self.assertIn('results', data)
        self.assertEqual(len(data['results']), 2) # Should have initial version and v2

        # Check if the current version is marked correctly
        for version_data in data['results']:
            if version_data['version_id'] == self.initial_version_id:
                self.assertFalse(version_data['is_current'])
            elif version_data['version_id'] == str(v2.version_id):
                self.assertTrue(version_data['is_current'])
            else:
                self.fail("Unexpected version found in list.")

    def test_retrieve_specific_policy_version(self):
        """Test retrieving a specific policy version."""
        # Create a second version
        new_now_v2 = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now_v2):
            self.notify_policy.notify_level = NotifyLevel.none
            self.notify_policy.modified_by = self.user
            self.notify_policy.save()
        self.notify_policy.refresh_from_db()
        v2 = self.notify_policy.current_version

        # Retrieve the initial version
        url = self.policy_version_detail_url(self.initial_version_id)
        response = self.client.get(url)
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        data = response.json()
        self.assertEqual(data['version_id'], self.initial_version_id)
        self.assertEqual(data['notify_level'], NotifyLevel.all)
        self.assertEqual(data['created_by'], self.user.username)
        self.assertIsNone(data['previous_version_id'])

        # Retrieve the second version
        url_v2 = self.policy_version_detail_url(str(v2.version_id))
        response_v2 = self.client.get(url_v2)
        self.assertEqual(response_v2.status_code, status.HTTP_200_OK)
        data_v2 = response_v2.json()
        self.assertEqual(data_v2['version_id'], str(v2.version_id))
        self.assertEqual(data_v2['notify_level'], NotifyLevel.none)
        self.assertEqual(data_v2['created_by'], self.user.username)
        self.assertEqual(data_v2['previous_version_id'], self.initial_version_id)

    def test_revert_policy_to_version(self):
        """Test reverting a policy to a specific version."""
        # Create v2
        new_now_v2 = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now_v2):
            self.notify_policy.notify_level = NotifyLevel.none
            self.notify_policy.modified_by = self.user
            self.notify_policy.save()
        self.notify_policy.refresh_from_db()
        v2_current_after_update = self.notify_policy.current_version # This is v2

        # Store v1 for reverting
        v1_to_revert_to = NotifyPolicyVersion.objects.get(pk=self.initial_version_id)

        revert_data = {
            'version_id': str(v1_to_revert_to.version_id),
        }
        response = self.client.post(self.policy_revert_url, data=revert_data)
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        data = response.json()

        # Check the response - it should be the new version created by reverting
        self.assertIn('version_id', data)
        self.assertNotEqual(data['version_id'], self.initial_version_id)
        self.assertNotEqual(data['version_id'], str(v2_current_after_update.version_id)) # New version should not be v1 or v2

        # Verify model state after revert
        self.notify_policy.refresh_from_db()
        new_reverted_version = self.notify_policy.current_version

        self.assertEqual(new_reverted_version.previous_version.version_id, v2_current_after_update.version_id) # New version points back to v2
        self.assertEqual(new_reverted_version.notify_level, v1_to_revert_to.notify_level) # Content matches v1
        self.assertEqual(new_reverted_version.created_by, self.user) # Revert action performed by current user

        # Check audit log for revert action
        self.assertEqual(AuditLog.objects.filter(action=AuditLogAction.REVERT).count(), 1)
        audit_log = AuditLog.objects.get(action=AuditLogAction.REVERT)
        self.assertEqual(audit_log.user, self.user)
        self.assertEqual(audit_log.policy_version, new_reverted_version) # Audit log points to the new reverted version
        self.assertEqual(audit_log.action, AuditLogAction.REVERT)
        self.assertIn('reverted_from_version_id', audit_log.details)
        self.assertIn('reverted_to_version_id', audit_log.details)
        self.assertEqual(audit_log.details['reverted_from_version_id'], v2_current_after_update.version_id) # Reverted from v2
        self.assertEqual(audit_log.details['reverted_to_version_id'], new_reverted_version.version_id) # Reverted to the new version

    def test_revert_to_current_version(self):
        """Test reverting to the current version should return a success message without changes."""
        response = self.client.post(self.policy_revert_url, data={'version_id': self.initial_version_id})
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        data = response.json()
        self.assertEqual(data.get('detail'), "Policy is already at this version.")

    def test_revert_to_nonexistent_version(self):
        """Test reverting to a non-existent version should return 404."""
        non_existent_version_id = str(uuid.uuid4())
        response = self.client.post(self.policy_revert_url, data={'version_id': non_existent_version_id})
        self.assertEqual(response.status_code, status.HTTP_404_NOT_FOUND)

    def test_get_audit_logs(self):
        """Test retrieving audit logs for a policy."""
        # Create v2 and v3 to have multiple audit logs
        new_now_v2 = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now_v2):
            self.notify_policy.notify_level = NotifyLevel.none
            self.notify_policy.modified_by = self.user
            self.notify_policy.save()
        self.notify_policy.refresh_from_db()
        v2_version = self.notify_policy.current_version # This is v2

        new_now_v3 = timezone.now() + timezone.timedelta(minutes=20)
        with patch('django.utils.timezone.now', return_value=new_now_v3):
            self.notify_policy.web_notify_level = False
            self.notify_policy.modified_by = self.user
            self.notify_policy.save()
        self.notify_policy.refresh_from_db()
        v3_version = self.notify_policy.current_version # This is v3

        # Retrieve all audit logs for this policy
        response = self.client.get(self.policy_audit_logs_url)
        self.assertEqual(response.status_code, status.HTTP_200_OK)
        data = response.json()
        self.assertIn('results', data)
        self.assertEqual(len(data['results']), 3) # Initial create, update to v2, update to v3

        # Check that actions are correctly represented (e.g., 'UPDATE' instead of integer)
        actions = [log['action'] for log in data['results']]
        self.assertIn(AuditLogAction.CREATE.label, actions)
        self.assertIn(AuditLogAction.UPDATE.label, actions) # Should appear twice

        # Test filtering
        # Filter by action (UPDATE)
        response_filtered_action = self.client.get(f"{self.policy_audit_logs_url}?action={AuditLogAction.UPDATE}")
        self.assertEqual(response_filtered_action.status_code, status.HTTP_200_OK)
        data_filtered_action = response_filtered_action.json()
        self.assertEqual(len(data_filtered_action['results']), 2) # Two updates occurred (v2 and v3)

        # Filter by user
        response_filtered_user = self.client.get(f"{self.policy_audit_logs_url}?user_id={self.user.pk}")
        self.assertEqual(response_filtered_user.status_code, status.HTTP_200_OK)
        data_filtered_user = response_filtered_user.json()
        self.assertEqual(len(data_filtered_user['results']), 3) # All logs by this user

        # Filter by version ID (e.g., logs related to v3 creation)
        response_filtered_version = self.client.get(f"{self.policy_audit_logs_url}?policy_version_id={str(v3_version.version_id)}")
        self.assertEqual(response_filtered_version.status_code, status.HTTP_200_OK)
        data_filtered_version = response_filtered_version.json()
        self.assertEqual(len(data_filtered_version['results']), 1) # Only the log for v3 creation
        self.assertEqual(data_filtered_version['results'][0]['policy_version_id'], str(v3_version.version_id))

    def test_policy_creation_without_project_in_data(self):
        """Test creating a policy without providing a project ID."""
        new_policy_data = {
            'notify_level': NotifyLevel.none,
        }
        response = self.client.post(self.policy_list_url, data=new_policy_data)
        self.assertEqual(response.status_code, status.HTTP_400_BAD_REQUEST)
        # Check for specific error message from the API view's validation
        self.assertIn('Project ID is required', response.json()['detail'])

    def test_policy_retrieve_nonexistent(self):
        """Test retrieving a policy that does not exist."""
        non_existent_pk = 9999
        # Need to use the correct URL reverse name for detail view
        url = reverse('notify-policies-detail', kwargs={'pk': non_existent_pk})
        response = self.client.get(url)
        self.assertEqual(response.status_code, status.HTTP_404_NOT_FOUND)

    def test_policy_update_nonexistent(self):
        """Test updating a policy that does not exist."""
        non_existent_pk = 9999
        url = reverse('notify-policies-detail', kwargs={'pk': non_existent_pk})
        response = self.client.patch(url, data={'notify_level': NotifyLevel.none})
        self.assertEqual(response.status_code, status.HTTP_404_NOT_FOUND)

    def test_access_policy_for_unauthorized_user(self):
        """Test unauthorized users cannot access policies."""
        # Test unauthenticated access
        self.client.logout()
        response_list = self.client.get(self.policy_list_url)
        self.assertEqual(response_list.status_code, status.HTTP_401_UNAUTHORIZED)

        response_detail = self.client.get(self.policy_detail_url)
        self.assertEqual(response_detail.status_code, status.HTTP_401_UNAUTHORIZED)

        # Test authenticated but unauthorized user access (e.g., accessing another user's policy)
        self.client.force_login(self.other_user)
        # Assuming other_user is NOT associated with self.project or self.notify_policy, access should be denied.
        # get_object_or_error in the API view typically raises 404 or 403 if the object doesn't exist for the user.
        response_other_user_access = self.client.get(self.policy_detail_url)
        # Check for either 404 (not found for this user) or 403 (forbidden)
        self.assertIn(response_other_user_access.status_code, [status.HTTP_404_NOT_FOUND, status.HTTP_403_FORBIDDEN])
