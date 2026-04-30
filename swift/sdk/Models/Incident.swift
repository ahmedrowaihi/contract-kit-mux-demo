import Foundation

public struct Incident: Codable {
    public let threshold: Double
    public let status: String
    public let startedAt: String
    public let severity: String
    public let sampleSizeUnit: String
    public let sampleSize: Int64
    public let resolvedAt: String
    public let notifications: [IncidentNotification]
    public let notificationRules: [IncidentNotificationRule]
    public let measurement: String
    public let measuredValueOnClose: Double
    public let measuredValue: Double
    public let incidentKey: String
    public let impact: String
    public let id: String
    public let errorDescription: String
    public let description: String
    public let breakdowns: [IncidentBreakdown]
    public let affectedViewsPerHourOnOpen: Int64
    public let affectedViewsPerHour: Int64
    public let affectedViews: Int64

    public init(
        threshold: Double,
        status: String,
        startedAt: String,
        severity: String,
        sampleSizeUnit: String,
        sampleSize: Int64,
        resolvedAt: String,
        notifications: [IncidentNotification],
        notificationRules: [IncidentNotificationRule],
        measurement: String,
        measuredValueOnClose: Double,
        measuredValue: Double,
        incidentKey: String,
        impact: String,
        id: String,
        errorDescription: String,
        description: String,
        breakdowns: [IncidentBreakdown],
        affectedViewsPerHourOnOpen: Int64,
        affectedViewsPerHour: Int64,
        affectedViews: Int64
    ) {
        self.threshold = threshold
        self.status = status
        self.startedAt = startedAt
        self.severity = severity
        self.sampleSizeUnit = sampleSizeUnit
        self.sampleSize = sampleSize
        self.resolvedAt = resolvedAt
        self.notifications = notifications
        self.notificationRules = notificationRules
        self.measurement = measurement
        self.measuredValueOnClose = measuredValueOnClose
        self.measuredValue = measuredValue
        self.incidentKey = incidentKey
        self.impact = impact
        self.id = id
        self.errorDescription = errorDescription
        self.description = description
        self.breakdowns = breakdowns
        self.affectedViewsPerHourOnOpen = affectedViewsPerHourOnOpen
        self.affectedViewsPerHour = affectedViewsPerHour
        self.affectedViews = affectedViews
    }

    enum CodingKeys: String, CodingKey {
        case threshold
        case status
        case startedAt = "started_at"
        case severity
        case sampleSizeUnit = "sample_size_unit"
        case sampleSize = "sample_size"
        case resolvedAt = "resolved_at"
        case notifications
        case notificationRules = "notification_rules"
        case measurement
        case measuredValueOnClose = "measured_value_on_close"
        case measuredValue = "measured_value"
        case incidentKey = "incident_key"
        case impact
        case id
        case errorDescription = "error_description"
        case description
        case breakdowns
        case affectedViewsPerHourOnOpen = "affected_views_per_hour_on_open"
        case affectedViewsPerHour = "affected_views_per_hour"
        case affectedViews = "affected_views"
    }
}
