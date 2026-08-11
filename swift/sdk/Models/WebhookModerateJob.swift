import Foundation

public struct WebhookModerateJob: Codable {
    public let id: String
    public let passthrough: String?
    public let unitsConsumed: Int
    public let directive: WebhookModerateJob_Directive?
    public let createdAt: Int
    public let updatedAt: Int
    public let workflow: WebhookModerateJob_Workflow
    public let parameters: WebhookModerateJob_Parameters
    public let status: WebhookModerateJob_Status
    public let outputs: WebhookModerateJob_Outputs?
    public let errors: [WebhookModerateJob_Errors]?
    public let resources: WebhookModerateJob_Resources?

    public init(
        id: String,
        passthrough: String? = nil,
        unitsConsumed: Int,
        directive: WebhookModerateJob_Directive? = nil,
        createdAt: Int,
        updatedAt: Int,
        workflow: WebhookModerateJob_Workflow,
        parameters: WebhookModerateJob_Parameters,
        status: WebhookModerateJob_Status,
        outputs: WebhookModerateJob_Outputs? = nil,
        errors: [WebhookModerateJob_Errors]? = nil,
        resources: WebhookModerateJob_Resources? = nil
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
