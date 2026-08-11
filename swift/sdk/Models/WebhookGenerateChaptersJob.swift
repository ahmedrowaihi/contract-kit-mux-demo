import Foundation

public struct WebhookGenerateChaptersJob: Codable {
    public let id: String
    public let passthrough: String?
    public let unitsConsumed: Int
    public let directive: WebhookGenerateChaptersJob_Directive?
    public let createdAt: Int
    public let updatedAt: Int
    public let workflow: WebhookGenerateChaptersJob_Workflow
    public let parameters: WebhookGenerateChaptersJob_Parameters
    public let status: WebhookGenerateChaptersJob_Status
    public let outputs: WebhookGenerateChaptersJob_Outputs?
    public let errors: [WebhookGenerateChaptersJob_Errors]?
    public let resources: WebhookGenerateChaptersJob_Resources?

    public init(
        id: String,
        passthrough: String? = nil,
        unitsConsumed: Int,
        directive: WebhookGenerateChaptersJob_Directive? = nil,
        createdAt: Int,
        updatedAt: Int,
        workflow: WebhookGenerateChaptersJob_Workflow,
        parameters: WebhookGenerateChaptersJob_Parameters,
        status: WebhookGenerateChaptersJob_Status,
        outputs: WebhookGenerateChaptersJob_Outputs? = nil,
        errors: [WebhookGenerateChaptersJob_Errors]? = nil,
        resources: WebhookGenerateChaptersJob_Resources? = nil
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
