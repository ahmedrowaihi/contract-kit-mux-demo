import Foundation

public struct WebhookTranslateCaptionsJob: Codable {
    public let id: String
    public let passthrough: String?
    public let unitsConsumed: Int
    public let directive: WebhookTranslateCaptionsJob_Directive?
    public let createdAt: Int
    public let updatedAt: Int
    public let workflow: WebhookTranslateCaptionsJob_Workflow
    public let parameters: WebhookTranslateCaptionsJob_Parameters
    public let status: WebhookTranslateCaptionsJob_Status
    public let outputs: WebhookTranslateCaptionsJob_Outputs?
    public let errors: [WebhookTranslateCaptionsJob_Errors]?
    public let resources: WebhookTranslateCaptionsJob_Resources?

    public init(
        id: String,
        passthrough: String? = nil,
        unitsConsumed: Int,
        directive: WebhookTranslateCaptionsJob_Directive? = nil,
        createdAt: Int,
        updatedAt: Int,
        workflow: WebhookTranslateCaptionsJob_Workflow,
        parameters: WebhookTranslateCaptionsJob_Parameters,
        status: WebhookTranslateCaptionsJob_Status,
        outputs: WebhookTranslateCaptionsJob_Outputs? = nil,
        errors: [WebhookTranslateCaptionsJob_Errors]? = nil,
        resources: WebhookTranslateCaptionsJob_Resources? = nil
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
