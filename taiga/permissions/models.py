# -*- coding: utf-8 -*-
# This Source Code Form is subject to the terms of the Mozilla Public
# License, v. 2.0. If a copy of the MPL was not distributed with this
# file, You can obtain one at http://mozilla.org/MPL/2.0/.
#
# Copyright (c) 2021-present Kaleidos INC

from django.db import models
from django.conf import settings
from django.utils import timezone
from django.utils.translation import gettext_lazy as _

# Assuming Project model exists and is relevant for policies
# from taiga.projects.models import Project # Uncomment if policies are project-specific


class Policy(models.Model):
    """Represents a policy definition."""
    name = models.CharField(
        _("Policy Name"),
        max_length=255,
        unique=True,
        help_text=_("Unique name for the policy.")
    )
    description = models.TextField(
        _("Description"),
        blank=True,
        help_text=_("A brief description of the policy.")
    )
    # Link to the project if policies are project-specific.
    # If policies are global, this field can be removed.
    # project = models.ForeignKey(
    #     Project,
    #     on_delete=models.CASCADE,
    #     related_name='policies',
    #     verbose_name=_("Project")
    # )
    created_at = models.DateTimeField(_("Created At"), default=timezone.now)
    updated_at = models.DateTimeField(_("Updated At"), default=timezone.now)

    class Meta:
        verbose_name = _("Policy")
        verbose_name_plural = _("Policies")
        ordering = ['name']

    def __str__(self):
        return self.name

    def save(self, *args, **kwargs):
        self.updated_at = timezone.now()
        super().save(*args, **kwargs)


class PolicyVersion(models.Model):
    """Stores a historical version of a policy."""
    policy = models.ForeignKey(
        Policy,
        on_delete=models.CASCADE,
        related_name='versions',
        verbose_name=_("Policy")
    )
    version = models.PositiveIntegerField(
        _("Version Number"),
        help_text=_("The version number of the policy.")
    )
    # Store policy definition. JSONField is suitable for structured data.
    # If the definition is complex (e.g., nested rules), a JSONField is appropriate.
    # For simpler definitions, a TextField might suffice.
    definition = models.JSONField(
        _("Policy Definition"),
        help_text=_("The policy definition for this version (e.g., JSON structure).")
    )
    created_at = models.DateTimeField(_("Created At"), default=timezone.now)
    created_by = models.ForeignKey(
        settings.AUTH_USER_MODEL,
        on_delete=models.SET_NULL,
        null=True,
        blank=True,
        related_name='policy_versions_created',
        verbose_name=_("Created By")
    )

    class Meta:
        verbose_name = _("Policy Version")
        verbose_name_plural = _("Policy Versions")
        ordering = ['-version']
        unique_together = ('policy', 'version') # Ensure version uniqueness per policy

    def __str__(self):
        return f"v{self.version} of {self.policy.name}"


class AuditLog(models.Model):
    """Logs all significant actions performed on policies."""
    ACTION_CHOICES = (
        ('CREATE', _("Create")),
        ('UPDATE', _("Update")),
        ('DELETE', _("Delete")),
        ('REVERT', _("Revert")),
        ('VIEW', _("View")), # Optionally log view actions
    )

    action = models.CharField(
        _("Action"),
        max_length=50,
        choices=ACTION_CHOICES,
        help_text=_("The type of action performed.")
    )
    policy = models.ForeignKey(
        Policy,
        on_delete=models.SET_NULL,
        null=True,
        blank=True,
        related_name='audit_logs',
        verbose_name=_("Policy")
    )
    policy_version = models.ForeignKey(
        PolicyVersion,
        on_delete=models.SET_NULL,
        null=True,
        blank=True,
        related_name='audit_logs',
        verbose_name=_("Policy Version")
    )
    performed_at = models.DateTimeField(_("Performed At"), default=timezone.now)
    performed_by = models.ForeignKey(
        settings.AUTH_USER_MODEL,
        on_delete=models.SET_NULL,
        null=True,
        blank=True,
        related_name='audit_logs',
        verbose_name=_("Performed By")
    )
    details = models.TextField(
        _("Details"),
        blank=True,
        help_text=_("Additional details about the action, e.g., diff or specific changes.")
    )

    class Meta:
        verbose_name = _("Audit Log")
        verbose_name_plural = _("Audit Logs")
        ordering = ['-performed_at']

    def __str__(self):
        return f"{self.action} on {self.policy if self.policy else 'N/A'} at {self.performed_at.strftime('%Y-%m-%d %H:%M')}"

