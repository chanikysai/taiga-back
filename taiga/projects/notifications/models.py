# -*- coding: utf-8 -*-
# This Source Code Form is subject to the terms of the Mozilla Public
# License, v. 2.0. If a copy of the MPL was not distributed with this
# file, You can obtain one at http://mozilla.org/MPL/2.0/.
#
# Copyright (c) 2021-present Kaleidos INC

from django.conf import settings
from django.contrib.contenttypes.fields import GenericForeignKey

from django.db import models
from django.utils.translation import gettext_lazy as _
from django.utils import timezone

from taiga.base.db.models.fields import JSONField
from taiga.projects.history.choices import HISTORY_TYPE_CHOICES
from taiga.projects.occ.mixins import OCCModelMixin
from taiga.permissions.models import Policy, PolicyVersion

from .choices import NOTIFY_LEVEL_CHOICES, NotifyLevel


class NotifyPolicy(OCCModelMixin, models.Model):
    """
    This class represents a persistence for
    project user notifications preference.
    """
    policy = models.OneToOneField(Policy, on_delete=models.CASCADE, related_name='notify_policy', null=True)
    project = models.ForeignKey("projects.Project", related_name="notify_policies", on_delete=models.CASCADE)
    user = models.ForeignKey(settings.AUTH_USER_MODEL, related_name="notify_policies", on_delete=models.CASCADE)
    notify_level = models.SmallIntegerField(choices=NOTIFY_LEVEL_CHOICES)
    live_notify_level = models.SmallIntegerField(choices=NOTIFY_LEVEL_CHOICES, default=NotifyLevel.involved)
    web_notify_level = models.BooleanField(default=True, null=False, blank=True)

    created_at = models.DateTimeField(default=timezone.now)
    modified_at = models.DateTimeField()
    _importing = None

    class Meta:
        unique_together = ("project", "user",)
        ordering = ["created_at"]

    def save(self, *args, **kwargs):
        is_new = self.pk is None
        old_notify_policy = None

        if not is_new:
            old_notify_policy = NotifyPolicy.objects.get(pk=self.pk)

        super().save(*args, **kwargs)

        if is_new:
            policy_name = f"NotifyPolicy-{self.pk}-{self.project.slug}-{self.user.username}"
            policy = Policy.objects.create(name=policy_name)
            self.policy = policy
            super().save(update_fields=['policy']) # Save the link to the new Policy

        policy_definition = {
            "notify_level": self.notify_level,
            "live_notify_level": self.live_notify_level,
            "web_notify_level": self.web_notify_level,
            "project_id": self.project.pk,
            "user_id": self.user.pk,
        }

        # Check for changes in relevant fields to create a new PolicyVersion
        has_changed = False
        if is_new:
            has_changed = True
        elif old_notify_policy:
            if (old_notify_policy.notify_level != self.notify_level or
                old_notify_policy.live_notify_level != self.live_notify_level or
                old_notify_policy.web_notify_level != self.web_notify_level):
                has_changed = True

        if has_changed:
            latest_version = self.policy.versions.order_by('-version').first()
            new_version_number = (latest_version.version + 1) if latest_version else 1

            PolicyVersion.objects.create(
                policy=self.policy,
                version=new_version_number,
                definition=policy_definition,
                created_by=self.user, # Assuming the user saving NotifyPolicy is the one creating the version
                created_at=timezone.now()
            )

    @property
    def current_version(self):
        return self.policy.versions.order_by('-version').first()

    @property
    def previous_version(self):
        current = self.current_version
        if current and current.version > 1:
            return self.policy.versions.get(version=current.version - 1)
        return None

    @property
    def version_id(self):
        current = self.current_version
        return current.version if current else None


class HistoryChangeNotification(models.Model):
    """
    This class controls the pending notifications for an object, it should be instantiated
    or updated when an object requires notifications.
    """
    key = models.CharField(max_length=255, unique=False, editable=False)
    owner = models.ForeignKey(
        settings.AUTH_USER_MODEL,
        null=False,
        blank=False,
        verbose_name=_("owner"),
        related_name="+",
        on_delete=models.CASCADE,
    )
    created_datetime = models.DateTimeField(null=False, blank=False, auto_now_add=True,
                                            verbose_name=_("created date time"))
    updated_datetime = models.DateTimeField(null=False, blank=False, auto_now_add=True,
                                            verbose_name=_("updated date time"))
    history_entries = models.ManyToManyField("history.HistoryEntry",
                                             verbose_name=_("history entries"),
                                             related_name="+")
    notify_users = models.ManyToManyField(settings.AUTH_USER_MODEL,
                                             verbose_name=_("notify users"),
                                             related_name="+")
    project = models.ForeignKey(
        "projects.Project",
        null=False,
        blank=False,
        verbose_name=_("project"),
        related_name="+",
        on_delete=models.CASCADE,
    )

    history_type = models.SmallIntegerField(choices=HISTORY_TYPE_CHOICES)

    class Meta:
        unique_together = ("key", "owner", "project", "history_type")


class Watched(models.Model):
    content_type = models.ForeignKey("contenttypes.ContentType", on_delete=models.CASCADE)
    object_id = models.PositiveIntegerField()
    content_object = GenericForeignKey("content_type", "object_id")
    user = models.ForeignKey(
        settings.AUTH_USER_MODEL,
        blank=False,
        null=False,
        related_name="watched",
        verbose_name=_("user"),
        on_delete=models.CASCADE
    )
    created_date = models.DateTimeField(auto_now_add=True, null=False, blank=False,
                                        verbose_name=_("created date"))
    project = models.ForeignKey(
        "projects.Project",
        null=False,
        blank=False,
        verbose_name=_("project"),
        related_name="watched",
        on_delete=models.CASCADE
    )
    class Meta:
        verbose_name = _("Watched")
        verbose_name_plural = _("Watched")
        unique_together = ("content_type", "object_id", "user", "project")


class WebNotification(models.Model):
    created = models.DateTimeField(default=timezone.now, db_index=True)
    read = models.DateTimeField(default=None, null=True)
    user = models.ForeignKey(
        settings.AUTH_USER_MODEL,
        related_name="web_notifications",
        on_delete=models.CASCADE
    )
    event_type = models.PositiveIntegerField()
    data = JSONField()
