package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Incident(
    public val threshold: Double,
    public val status: String,
    @SerialName("started_at") public val startedAt: String,
    public val severity: String,
    @SerialName("sample_size_unit") public val sampleSizeUnit: String,
    @SerialName("sample_size") public val sampleSize: Long,
    @SerialName("resolved_at") public val resolvedAt: String,
    public val notifications: List<IncidentNotification>,
    @SerialName("notification_rules") public val notificationRules: List<IncidentNotificationRule>,
    public val measurement: String,
    @SerialName("measured_value_on_close") public val measuredValueOnClose: Double,
    @SerialName("measured_value") public val measuredValue: Double,
    @SerialName("incident_key") public val incidentKey: String,
    public val impact: String,
    public val id: String,
    @SerialName("error_description") public val errorDescription: String,
    public val description: String,
    public val breakdowns: List<IncidentBreakdown>,
    @SerialName("affected_views_per_hour_on_open") public val affectedViewsPerHourOnOpen: Long,
    @SerialName("affected_views_per_hour") public val affectedViewsPerHour: Long,
    @SerialName("affected_views") public val affectedViews: Long,
)
