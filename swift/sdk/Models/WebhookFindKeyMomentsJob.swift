import Foundation

public struct WebhookFindKeyMomentsJob: Codable {
    public let id: String
    public let passthrough: String?
    public let unitsConsumed: Int
    public let directive: WebhookFindKeyMomentsJob_Directive?
    public let createdAt: Int
    public let updatedAt: Int
    public let workflow: WebhookFindKeyMomentsJob_Workflow
    public let parameters: WebhookFindKeyMomentsJob_Parameters
    public let status: WebhookFindKeyMomentsJob_Status
    public let outputs: WebhookFindKeyMomentsJob_Outputs?
    public let errors: [WebhookFindKeyMomentsJob_Errors]?
    public let resources: WebhookFindKeyMomentsJob_Resources?

    public init(
        id: String,
        passthrough: String? = nil,
        unitsConsumed: Int,
        directive: WebhookFindKeyMomentsJob_Directive? = nil,
        createdAt: Int,
        updatedAt: Int,
        workflow: WebhookFindKeyMomentsJob_Workflow,
        parameters: WebhookFindKeyMomentsJob_Parameters,
        status: WebhookFindKeyMomentsJob_Status,
        outputs: WebhookFindKeyMomentsJob_Outputs? = nil,
        errors: [WebhookFindKeyMomentsJob_Errors]? = nil,
        resources: WebhookFindKeyMomentsJob_Resources? = nil
    ) {
        self.id = id
        self.passthrough = passthrough
        self.unitsConsumed = unitsConsumed
        self.directive = directive
        self.createdAt = createdAt
        self.updatedAt = updatedAt
        self.workflow = workflow
        self.parameters = parameters
        self.status = status
        self.outputs = outputs
        self.errors = errors
        self.resources = resources
    }

    enum CodingKeys: String, CodingKey {
        case id
        case passthrough
        case unitsConsumed = "units_consumed"
        case directive
        case createdAt = "created_at"
        case updatedAt = "updated_at"
        case workflow
        case parameters
        case status
        case outputs
        case errors
        case resources
    }
}
