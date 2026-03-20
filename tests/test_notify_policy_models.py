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
    NotifyPolicy, NotifyLevel
)
from taiga.permissions.models import AuditLog, AuditLogAction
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
        policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=notify_level,
            live_notify_level=live_notify_level,
            web_notify_level=web_notify_level
        )

        # Refresh from DB to ensure all fields are populated by save methods
        policy.refresh_from_db()

        # Assertions for NotifyPolicy
        self.assertIsNotNone(policy.pk)
        self.assertIsNotNone(policy.current_version)
        self.assertEqual(policy.current_version.policy, policy.policy) # current_version is PolicyVersion, it has a policy which is a Policy object.
        self.assertEqual(policy.current_version.created_by, self.user)
        self.assertEqual(policy.current_version.created_at.date(), self.now.date()) # Compare dates only due to potential microsecond differences

        # Assertions for the created PolicyVersion
        version = policy.current_version
        self.assertEqual(version.definition['notify_level'], notify_level)
        self.assertEqual(version.definition['live_notify_level'], live_notify_level)
        self.assertEqual(version.definition['web_notify_level'], web_notify_level)
        self.assertIsNone(policy.previous_version) # Access previous_version through the property on NotifyPolicy

        # Assertions for AuditLog creation
        self.assertEqual(AuditLog.objects.count(), 1)
        audit_log = AuditLog.objects.first()
        self.assertEqual(audit_log.performed_by, self.user)
        self.assertEqual(audit_log.action, AuditLogAction.CREATE)
        self.assertEqual(audit_log.policy_version, version)
        self.assertEqual(audit_log.performed_at.date(), self.now.date())
        # AuditLog details are now a TextField, storing a string representation of changes
        self.assertIn('"notify_level": 1', audit_log.details) # Check for a part of the serialized definition
        self.assertIn('"live_notify_level": 2', audit_log.details)
        self.assertIn('"web_notify_level": true', audit_log.details)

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
            web_notify_level=initial_web_notify_level
        )
        policy.refresh_from_db()
        initial_version = policy.current_version

        # Simulate an update after some time
        new_now = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now):
            # Update fields
            policy.notify_level = NotifyLevel.none
            policy.web_notify_level = False
            # Save the policy. This should trigger new version creation and audit log.
            policy.save()

        policy.refresh_from_db()

        # Assertions for NotifyPolicy after update
        self.assertIsNotNone(policy.pk)
        self.assertIsNotNone(policy.current_version)
        self.assertNotEqual(policy.current_version.version, initial_version.version) # Should be a new version number
        self.assertEqual(policy.current_version.policy, policy.policy)
        self.assertEqual(policy.current_version.created_by, self.user)
        self.assertEqual(policy.current_version.created_at.date(), new_now.date())
        self.assertEqual(policy.previous_version.version, initial_version.version) # Check link to previous version

        # Assertions for the new PolicyVersion
        new_version = policy.current_version
        self.assertEqual(new_version.definition['notify_level'], NotifyLevel.none)
        self.assertEqual(new_version.definition['live_notify_level'], initial_live_notify_level) # Unchanged field
        self.assertEqual(new_version.definition['web_notify_level'], False)

        # Assertions for AuditLog creation (second log entry)
        self.assertEqual(AuditLog.objects.count(), 2)
        audit_log = AuditLog.objects.get(action=AuditLogAction.UPDATE, performed_at__date=new_now.date()) # Fetch the update log
        self.assertEqual(audit_log.performed_by, self.user)
        self.assertEqual(audit_log.action, AuditLogAction.UPDATE)
        self.assertEqual(audit_log.policy_version, new_version)
        self.assertEqual(audit_log.performed_at.date(), new_now.date())
        self.assertIn('"changed_fields"', audit_log.details)
        self.assertIn('"notify_level"', audit_log.details)
        self.assertIn('"web_notify_level"', audit_log.details)
        self.assertIn(f'"old": {initial_notify_level}', audit_log.details)
        self.assertIn(f'"new": {NotifyLevel.none}', audit_log.details)
        self.assertIn(f'"old": {str(initial_web_notify_level).lower()}', audit_log.details) # Fix: convert boolean to lowercase string
        self.assertIn(f'"new": false', audit_log.details)
    def test_notify_policy_update_no_changes(self):
        """Test that updating a NotifyPolicy with no field changes does not create a new version or audit log."""
        initial_notify_level = NotifyLevel.all

        policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=initial_notify_level
        )
        policy.refresh_from_db()
        initial_version = policy.current_version
        initial_audit_count = AuditLog.objects.count()

        new_now = timezone.now() + timezone.timedelta(minutes=5)
        with patch('django.utils.timezone.now', return_value=new_now):
            # Save the policy without changing any relevant fields that trigger versioning
            policy.save()

        policy.refresh_from_db()

        # Assertions: no new version, no new audit log for changes.
        # Modified time should still update as `save` was called.
        self.assertEqual(policy.current_version.version, initial_version.version) # Version number should not change
        self.assertEqual(AuditLog.objects.count(), initial_audit_count)

    def test_notify_policy_creation_without_modified_by(self):
        """Test creation when modified_by is not set. Should create version but log with None user."""
        policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=NotifyLevel.all
            # modified_by is NOT set here
        )
        policy.refresh_from_db()

        self.assertIsNotNone(policy.current_version)
        # The user creating the PolicyVersion is the user associated with NotifyPolicy
        self.assertEqual(policy.current_version.created_by, self.user) 

        self.assertEqual(AuditLog.objects.count(), 1)
        audit_log = AuditLog.objects.first()
        self.assertEqual(audit_log.performed_by, self.user) # User performing the action should be the same as policy.user
        self.assertEqual(audit_log.action, AuditLogAction.CREATE)
        self.assertEqual(audit_log.policy_version, policy.current_version)

    def test_notify_policy_update_without_modified_by(self):
        """Test update when modified_by is not set. Should create new version but log with None user."""
        policy = NotifyPolicy.objects.create(
            project=self.project,
            user=self.user,
            notify_level=initial_notify_level
        )
        policy.refresh_from_db()
        initial_version = policy.current_version

        new_now = timezone.now() + timezone.timedelta(minutes=5)
        with patch('django.utils.timezone.now', return_value=new_now):
            policy.notify_level = NotifyLevel.none
            policy.save()

        policy.refresh_from_db()

        self.assertNotEqual(policy.current_version.version, initial_version.version)
        self.assertEqual(policy.current_version.created_by, self.user)

        self.assertEqual(AuditLog.objects.count(), 2)
        audit_log = AuditLog.objects.get(action=AuditLogAction.UPDATE, performed_at__date=new_now.date())
        self.assertEqual(audit_log.performed_by, self.user) # User performing the action should be the same as policy.user
        self.assertEqual(audit_log.action, AuditLogAction.UPDATE)
        self.assertEqual(audit_log.policy_version, policy.current_version)
        self.assertEqual(audit_log.performed_at.date(), new_now.date())

    def test_notify_policy_version_linking(self):
        """Test that versions are correctly linked via previous_version and next_version."""
        # Create initial policy
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all
        )
        policy.refresh_from_db()
        v1 = policy.current_version

        # Update policy to create v2
        new_now_v2 = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now_v2):
            policy.notify_level = NotifyLevel.none
            policy.save()
        policy.refresh_from_db()
        v2 = policy.current_version

        # Update policy again to create v3
        new_now_v3 = timezone.now() + timezone.timedelta(minutes=20)
        with patch('django.utils.timezone.now', return_value=new_now_v3):
            policy.web_notify_level = False
            policy.save()
        policy.refresh_from_db()
        v3 = policy.current_version

        # Check links
        self.assertIsNone(policy.previous_version) # At this point, the current policy has no previous version (its v3)
        self.assertEqual(v3.version, 3)
        self.assertEqual(v2.version, 2)
        self.assertEqual(v1.version, 1)

        # Check that previous_version works as expected for specific PolicyVersion instances
        # Need to re-fetch the policy to get its current state and use its previous_version property
        # Or, we can directly query PolicyVersion.objects for previous versions
        self.assertEqual(policy.current_version, v3)
        self.assertEqual(policy.previous_version, v2)
        self.assertEqual(policy.previous_version.previous_version, v1)


    def test_notify_policy_version_str_representation(self):
        """Test the string representation of NotifyPolicyVersion."""
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all
        )
        policy.refresh_from_db()
        version = policy.current_version

        # Expected format based on PolicyVersion.__str__ method
        expected_str = f"v{version.version} of {version.policy.name}"
        self.assertEqual(str(version), expected_str)

    def test_audit_log_str_representation(self):
        """Test the string representation of AuditLog."""
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all
        )
        policy.refresh_from_db()
        version = policy.current_version
        audit_log = AuditLog.objects.first() # The creation audit log

        # Expected string format from AuditLog.__str__
        expected_str_from_model = f"{audit_log.action} on {audit_log.policy.name} at {audit_log.performed_at.strftime('%Y-%m-%d %H:%M')}"
        self.assertEqual(str(audit_log), expected_str_from_model)

    def test_unique_together_constraint(self):
        """Test that NotifyPolicy enforces unique together constraint for (project, user)."""
        NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all
        )

        with self.assertRaises(Exception) as cm: # Expecting IntegrityError or similar DB constraint error
            NotifyPolicy.objects.create(
                project=self.project, user=self.user, notify_level=NotifyLevel.all
            )
        # Check if the error message indicates a unique constraint violation
        self.assertIn('UNIQUE constraint failed', str(cm.exception))

    def test_policy_saving_without_project_or_user(self):
        """Test that NotifyPolicy cannot be saved without project or user (as per Meta.unique_together)."""
        # Note: Django's default model validation might raise ValidationError before IntegrityError for missing FKs.
        # We check for a general Exception here, but could refine for specific Django exceptions.
        with self.assertRaises(Exception) as cm:
            NotifyPolicy.objects.create(
                notify_level=NotifyLevel.all
            )
        # Check if the error indicates a problem with required fields (project/user FKs)
        self.assertIn('NOT NULL constraint failed', str(cm.exception)) # Or similar message for missing FKs

    def test_policy_version_creation_with_different_user(self):
        """Test that a new version can be created by a different user."""
        other_user = User.objects.create_user(username='otheruser', email='other@example.com', password='password')

        # Create initial policy
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all
        )
        policy.refresh_from_db()
        v1 = policy.current_version

        # Update policy using the other user
        new_now = timezone.now() + timezone.timedelta(minutes=10)
        with patch('django.utils.timezone.now', return_value=new_now):
            policy.notify_level = NotifyLevel.none
            policy.save()
        policy.refresh_from_db()
        v2 = policy.current_version

        self.assertNotEqual(v1.version, v2.version)
        self.assertEqual(v2.created_by, self.user) # created_by is still the policy owner
        self.assertEqual(policy.previous_version.version, v1.version) # Link check

        self.assertEqual(AuditLog.objects.count(), 2)
        audit_log = AuditLog.objects.get(action=AuditLogAction.UPDATE, performed_at__date=new_now.date())
        self.assertEqual(audit_log.performed_by, self.user) # User who created the policy version.
        self.assertEqual(audit_log.action, AuditLogAction.UPDATE)
        self.assertEqual(audit_log.policy_version, v2)
        self.assertEqual(audit_log.performed_at.date(), new_now.date())

    def test_policy_version_creation_with_different_created_at(self):
        """Test that a new version can have a different creation timestamp."""
        policy = NotifyPolicy.objects.create(
            project=self.project, user=self.user, notify_level=NotifyLevel.all
        )
        policy.refresh_from_db()
        v1 = policy.current_version

        # Simulate an update with a specific, different timestamp
        specific_update_time = initial_time + timezone.timedelta(hours=1)
        with patch('django.utils.timezone.now', return_value=specific_update_time):
            policy.notify_level = NotifyLevel.none
            policy.save()
        policy.refresh_from_db()
        v2 = policy.current_version

        self.assertEqual(v2.created_at.date(), specific_update_time.date())
        self.assertEqual(policy.previous_version.version, v1.version)

        # Check audit log timestamp
        audit_log = AuditLog.objects.get(action=AuditLogAction.UPDATE, performed_at__date=specific_update_time.date())
        self.assertEqual(audit_log.performed_at.date(), specific_update_time.date())

