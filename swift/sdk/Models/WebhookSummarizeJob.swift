import Foundation

public struct WebhookSummarizeJob: Codable {
    public let id: String
    public let passthrough: String?
    public let unitsConsumed: Int
    public let directive: WebhookSummarizeJob_Directive?
    public let createdAt: Int
    public let updatedAt: Int
    public let workflow: WebhookSummarizeJob_Workflow
    public let parameters: WebhookSummarizeJob_Parameters
    public let status: WebhookSummarizeJob_Status
    public let outputs: WebhookSummarizeJob_Outputs?
    public let errors: [WebhookSummarizeJob_Errors]?
    public let resources: WebhookSummarizeJob_Resources?

    public init(
        id: String,
        passthrough: String? = nil,
        unitsConsumed: Int,
        directive: WebhookSummarizeJob_Directive? = nil,
        createdAt: Int,
        updatedAt: Int,
        workflow: WebhookSummarizeJob_Workflow,
        parameters: WebhookSummarizeJob_Parameters,
        status: WebhookSummarizeJob_Status,
        outputs: WebhookSummarizeJob_Outputs? = nil,
        errors: [WebhookSummarizeJob_Errors]? = nil,
        resources: WebhookSummarizeJob_Resources? = nil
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
