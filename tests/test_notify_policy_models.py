# -*- coding: utf-8 -*-
# This Source Code Form is subject to the terms of the Mozilla Public
# License, v. 2.0. If a copy of the MPL was not distributed with this
# file, You can obtain one at http://mozilla.org/MPL/2.0/.
#
# Copyright (c) 2021-present Kaleidos INC

from django.test import TestCase
from django.utils import timezone
from django.contrib.auth import get_user_model
from django.core.exceptions import ObjectDoesNotExist
import uuid

from taiga.projects.models import Project
from taiga.projects.notifications.models import (
    NotifyPolicy, NotifyPolicyVersion, AuditLog, AuditLogAction, NotifyLevel
)
from taiga.projects.notifications.choices import NOTIFY_LEVEL_CHOICES # Import choices if needed directly
from unittest.mock import patch, MagicMock

# Mock necessary components if not setting up a full test environment
# For simplicity, we'll assume basic Project and User can be instantiated or mocked.
User = get_user_model()

class NotifyPolicyModelTests(TestCase):

    def setUp(self):
        """Set up test data."""
        self.user = User.objects.create_user(username='testuser', email='test@example.com', password='password')
        self.project = Project.objects.create(name='Test Project', slug='test-project', owner=self.user)
        # Mock timezone.now for predictable timestamps
        self.now = timezone.now()
        patcher = patch('django.utils.timezone.now', return_value=self.now)
        self.mock_now = patcher.start()
        self.addCleanup(patcher.stop)

    def test_notify_policy_creation_and_initial_version(self):
        """Test that creating a NotifyPolicy also creates its first version and an audit log."""
        # Initial policy data
        notify_level = NotifyLevel.all
        live_notify_level = NotifyLevel.involved
        web_notify_level = True

        # Create the NotifyPolicy
        # Ensure modified_by and created_at are set for the save method to work correctly
        policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=notify_level,
            live_notify_level=live_notify_level,
            web_notify_level=web_notify_level,
            modified_by=self.user,
            created_at=self.now,
            modified_at=self.now # Set modified_at for initial save
        )

        # Refresh from DB to ensure all fields are populated by save methods
        policy.refresh_from_db()

        # Assertions for NotifyPolicy
        self.assertIsNotNone(policy.pk)
        self.assertIsNotNone(policy.current_version)
        self.assertEqual(policy.current_version.policy, policy)
        self.assertEqual(policy.current_version.created_by, self.user)
        self.assertEqual(policy.current_version.created_at, self.now)

        # Assertions for the created NotifyPolicyVersion
        version = policy.current_version
        self.assertEqual(version.notify_level, notify_level)
        self.assertEqual(version.live_notify_level, live_notify_level)
        self.assertEqual(version.web_notify_level, web_notify_level)
        self.assertIsNone(version.previous_version) # First version has no previous

        # Assertions for AuditLog creation
        self.assertEqual(AuditLog.objects.count(), 1)
        audit_log = AuditLog.objects.first()
        self.assertEqual(audit_log.user, self.user)
        self.assertEqual(audit_log.action, AuditLogAction.CREATE)
        self.assertEqual(audit_log.policy_version, version)
        self.assertEqual(audit_log.timestamp, self.now)
        self.assertIn('initial_fields', audit_log.details)
        self.assertEqual(audit_log.details['initial_fields']['notify_level'], notify_level)
        self.assertEqual(audit_log.details['initial_fields']['live_notify_level'], live_notify_level)
        self.assertEqual(audit_log.details['initial_fields']['web_notify_level'], web_notify_level)

    def test_notify_policy_update_creates_new_version_and_audit(self):
        """Test that updating a NotifyPolicy creates a new version and an audit log."""
        # First, create an initial policy and version
        initial_notify_level = NotifyLevel.all
        initial_live_notify_level = NotifyLevel.involved
        initial_web_notify_level = True

        policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=initial_notify_level,
            live_notify_level=initial_live_notify_level,
            web_notify_level=initial_web_notify_level,
            modified_by=self.user,
            created_at=self.now,
            modified_at=self.now
        )
        policy.refresh_from_db()
        initial_version = policy.current_version

        # Simulate an update after some time
        new_now = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now):
            # Update fields
            policy.notify_level = NotifyLevel.none
            policy.web_notify_level = False
            policy.modified_by = self.user # User performing the update

            # Save the policy. This should trigger new version creation and audit log.
            policy.save()

        policy.refresh_from_db()

        # Assertions for NotifyPolicy after update
        self.assertIsNotNone(policy.current_version)
        self.assertNotEqual(policy.current_version, initial_version) # Should be a new version object
        self.assertEqual(policy.current_version.policy, policy)
        self.assertEqual(policy.current_version.created_by, self.user)
        self.assertEqual(policy.current_version.created_at, new_now)
        self.assertEqual(policy.current_version.previous_version, initial_version) # Check link to previous version

        # Assertions for the new NotifyPolicyVersion
        new_version = policy.current_version
        self.assertEqual(new_version.notify_level, NotifyLevel.none)
        self.assertEqual(new_version.live_notify_level, initial_live_notify_level) # Unchanged field
        self.assertEqual(new_version.web_notify_level, False)

        # Assertions for AuditLog creation (second log entry)
        self.assertEqual(AuditLog.objects.count(), 2)
        audit_log = AuditLog.objects.get(action=AuditLogAction.UPDATE) # Fetch the update log
        self.assertEqual(audit_log.user, self.user)
        self.assertEqual(audit_log.action, AuditLogAction.UPDATE)
        self.assertEqual(audit_log.policy_version, new_version)
        self.assertEqual(audit_log.timestamp, new_now)
        self.assertIn('changed_fields', audit_log.details)
        self.assertIn('notify_level', audit_log.details['changed_fields'])
        self.assertIn('web_notify_level', audit_log.details['changed_fields'])
        self.assertEqual(audit_log.details['changed_fields']['notify_level']['old'], initial_notify_level)
        self.assertEqual(audit_log.details['changed_fields']['notify_level']['new'], NotifyLevel.none)
        self.assertEqual(audit_log.details['changed_fields']['web_notify_level']['old'], initial_web_notify_level)
        self.assertEqual(audit_log.details['changed_fields']['web_notify_level']['new'], False)

    def test_notify_policy_update_no_changes(self):
        """Test that updating a NotifyPolicy with no field changes does not create a new version or audit log."""
        initial_notify_level = NotifyLevel.all

        policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=initial_notify_level,
            modified_by=self.user,
            created_at=self.now,
            modified_at=self.now
        )
        policy.refresh_from_db()
        initial_version = policy.current_version
        initial_audit_count = AuditLog.objects.count()

        new_now = timezone.now() + timezone.timedelta(minutes=5)
        with patch('django.utils.timezone.now', return_value=new_now):
            # Save the policy without changing any relevant fields that trigger versioning
            policy.modified_by = self.user # Set modified_by as it's used in save
            policy.save()

        policy.refresh_from_db()

        # Assertions: no new version, no new audit log for changes.
        # Modified time should still update as `save` was called.
        self.assertEqual(policy.current_version, initial_version)
        self.assertEqual(AuditLog.objects.count(), initial_audit_count)
        self.assertEqual(policy.modified_at.replace(tzinfo=None), new_now.replace(tzinfo=None))

    def test_notify_policy_creation_without_modified_by(self):
        """Test creation when modified_by is not set. Should create version but log with None user."""
        policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=NotifyLevel.all,
            created_at=self.now,
            modified_at=self.now
            # modified_by is NOT set here
        )
        policy.refresh_from_db()

        self.assertIsNotNone(policy.current_version)
        self.assertIsNone(policy.current_version.created_by) # Version created by None user

        self.assertEqual(AuditLog.objects.count(), 1)
        audit_log = AuditLog.objects.first()
        self.assertIsNone(audit_log.user) # User performing the action should be None
        self.assertEqual(audit_log.action, AuditLogAction.CREATE)
        self.assertEqual(audit_log.policy_version, policy.current_version)

    def test_notify_policy_update_without_modified_by(self):
        """Test update when modified_by is not set. Should create new version but log with None user."""
        initial_notify_level = NotifyLevel.all
        policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=initial_notify_level,
            modified_by=self.user, # Initial creation has modified_by
            created_at=self.now,
            modified_at=self.now
        )
        policy.refresh_from_db()
        initial_version = policy.current_version

        new_now = timezone.now() + timezone.timedelta(minutes=5)
        with patch('django.utils.timezone.now', return_value=new_now):
            policy.notify_level = NotifyLevel.none
            # modified_by is NOT set here for the update
            policy.save()

        policy.refresh_from_db()

        self.assertNotEqual(policy.current_version, initial_version)
        self.assertEqual(policy.current_version.created_by, None) # Version created by None user

        self.assertEqual(AuditLog.objects.count(), 2)
        audit_log = AuditLog.objects.get(action=AuditLogAction.UPDATE)
        self.assertIsNone(audit_log.user) # User performing the action should be None
        self.assertEqual(audit_log.action, AuditLogAction.UPDATE)
        self.assertEqual(audit_log.policy_version, policy.current_version)
        self.assertEqual(audit_log.timestamp, new_now)

    def test_notify_policy_version_linking(self):
        """Test that versions are correctly linked via previous_version and next_version."""
        # Create initial policy
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all,
            modified_by=self.user, created_at=self.now, modified_at=self.now
        )
        policy.refresh_from_db()
        v1 = policy.current_version

        # Update policy to create v2
        new_now_v2 = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now_v2):
            policy.notify_level = NotifyLevel.none
            policy.modified_by = self.user
            policy.save()
        policy.refresh_from_db()
        v2 = policy.current_version

        # Update policy again to create v3
        new_now_v3 = timezone.now() + timezone.timedelta(minutes=20)
        with patch('django.utils.timezone.now', return_value=new_now_v3):
            policy.web_notify_level = False
            policy.modified_by = self.user
            policy.save()
        policy.refresh_from_db()
        v3 = policy.current_version

        # Check links
        self.assertIsNone(v1.previous_version)
        self.assertEqual(v1.next_version.version_id, v2.version_id)

        self.assertEqual(v2.previous_version.version_id, v1.version_id)
        self.assertEqual(v2.next_version.version_id, v3.version_id)

        self.assertEqual(v3.previous_version.version_id, v2.version_id)
        self.assertIsNone(v3.next_version)

    def test_notify_policy_version_str_representation(self):
        """Test the string representation of NotifyPolicyVersion."""
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all,
            modified_by=self.user, created_at=self.now, modified_at=self.now
        )
        policy.refresh_from_db()
        version = policy.current_version

        # Expected format based on model's __str__ method
        expected_str = f"Version {version.version_id} of {policy.project.name} ({version.created_at.strftime('%Y-%m-%d %H:%M')})"
        self.assertEqual(str(version), expected_str)

    def test_audit_log_str_representation(self):
        """Test the string representation of AuditLog."""
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all,
            modified_by=self.user, created_at=self.now, modified_at=self.now
        )
        policy.refresh_from_db()
        version = policy.current_version
        audit_log = AuditLog.objects.first() # The creation audit log

        # Expected string format from AuditLog.__str__ and NotifyPolicyVersion.__str__
        expected_str_from_model = f"{audit_log.get_action_display()} on {str(version)} by {str(audit_log.user)} at {audit_log.timestamp}"
        self.assertEqual(str(audit_log), expected_str_from_model)

    def test_unique_together_constraint(self):
        """Test that NotifyPolicy enforces unique together constraint for (project, user)."""
        NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all,
            modified_by=self.user, created_at=self.now, modified_at=self.now
        )

        with self.assertRaises(Exception) as cm: # Expecting IntegrityError or similar DB constraint error
            NotifyPolicy.objects.create(
                project=self.project, user=self.user, notify_level=NotifyLevel.all,
                modified_by=self.user, created_at=self.now, modified_at=self.now
            )
        # Check if the error message indicates a unique constraint violation
        self.assertIn('UNIQUE constraint failed', str(cm.exception))

    def test_policy_saving_without_project_or_user(self):
        """Test that NotifyPolicy cannot be saved without project or user (as per Meta.unique_together)."""
        # Note: Django's default model validation might raise ValidationError before IntegrityError for missing FKs.
        # We check for a general Exception here, but could refine for specific Django exceptions.
        with self.assertRaises(Exception) as cm:
            NotifyPolicy.objects.create(
                notify_level=NotifyLevel.all,
                modified_by=self.user,
                created_at=self.now,
                modified_at=self.now
            )
        # Check if the error indicates a problem with required fields (project/user FKs)
        self.assertIn('NOT NULL constraint failed', str(cm.exception)) # Or similar message for missing FKs

    def test_policy_version_creation_with_different_user(self):
        """Test that a new version can be created by a different user."""
        other_user = User.objects.create_user(username='otheruser', email='other@example.com', password='password')

        # Create initial policy
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all,
            modified_by=self.user, created_at=self.now, modified_at=self.now
        )
        policy.refresh_from_db()
        v1 = policy.current_version

        # Update policy using the other user
        new_now = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now):
            policy.notify_level = NotifyLevel.none
            policy.modified_by = other_user # Update with a different user
            policy.save()
        policy.refresh_from_db()
        v2 = policy.current_version

        self.assertNotEqual(v1.version_id, v2.version_id)
        self.assertEqual(v2.created_by, other_user)
        self.assertEqual(v2.previous_version.version_id, v1.version_id) # Link check

        self.assertEqual(AuditLog.objects.count(), 2)
        audit_log = AuditLog.objects.get(action=AuditLogAction.UPDATE)
        self.assertEqual(audit_log.user, other_user)
        self.assertEqual(audit_log.policy_version, v2)
        self.assertEqual(audit_log.action, AuditLogAction.UPDATE)
        self.assertEqual(audit_log.timestamp, new_now)

    def test_policy_version_creation_with_different_created_at(self):
        """Test that a new version can have a different creation timestamp."""
        initial_time = timezone.now()
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all,
            modified_by=self.user, created_at=initial_time, modified_at=initial_time
        )
        policy.refresh_from_db()
        v1 = policy.current_version

        # Simulate an update with a specific, different timestamp
        specific_update_time = initial_time + timezone.timedelta(hours=1)
        with patch('django.utils.timezone.now', return_value=specific_update_time):
            policy.notify_level = NotifyLevel.none
            policy.modified_by = self.user
            policy.save()
        policy.refresh_from_db()
        v2 = policy.current_version

        self.assertEqual(v2.created_at, specific_update_time)
        self.assertEqual(v2.previous_version.version_id, v1.version_id)

        # Check audit log timestamp
        audit_log = AuditLog.objects.get(action=AuditLogAction.UPDATE)
        self.assertEqual(audit_log.timestamp, specific_update_time)

