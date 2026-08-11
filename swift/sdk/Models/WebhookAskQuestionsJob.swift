import Foundation

public struct WebhookAskQuestionsJob: Codable {
    public let id: String
    public let passthrough: String?
    public let unitsConsumed: Int
    public let directive: WebhookAskQuestionsJob_Directive?
    public let createdAt: Int
    public let updatedAt: Int
    public let workflow: WebhookAskQuestionsJob_Workflow
    public let parameters: WebhookAskQuestionsJob_Parameters
    public let status: WebhookAskQuestionsJob_Status
    public let outputs: WebhookAskQuestionsJob_Outputs?
    public let errors: [WebhookAskQuestionsJob_Errors]?
    public let resources: WebhookAskQuestionsJob_Resources?

    public init(
        id: String,
        passthrough: String? = nil,
        unitsConsumed: Int,
        directive: WebhookAskQuestionsJob_Directive? = nil,
        createdAt: Int,
        updatedAt: Int,
        workflow: WebhookAskQuestionsJob_Workflow,
        parameters: WebhookAskQuestionsJob_Parameters,
        status: WebhookAskQuestionsJob_Status,
        outputs: WebhookAskQuestionsJob_Outputs? = nil,
        errors: [WebhookAskQuestionsJob_Errors]? = nil,
        resources: WebhookAskQuestionsJob_Resources? = nil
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
