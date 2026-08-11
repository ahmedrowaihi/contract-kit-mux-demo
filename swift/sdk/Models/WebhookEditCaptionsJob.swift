import Foundation

public struct WebhookEditCaptionsJob: Codable {
    public let id: String
    public let passthrough: String?
    public let unitsConsumed: Int
    public let directive: WebhookEditCaptionsJob_Directive?
    public let createdAt: Int
    public let updatedAt: Int
    public let workflow: WebhookEditCaptionsJob_Workflow
    public let parameters: WebhookEditCaptionsJob_Parameters
    public let status: WebhookEditCaptionsJob_Status
    public let outputs: WebhookEditCaptionsJob_Outputs?
    public let errors: [WebhookEditCaptionsJob_Errors]?
    public let resources: WebhookEditCaptionsJob_Resources?

    public init(
        id: String,
        passthrough: String? = nil,
        unitsConsumed: Int,
        directive: WebhookEditCaptionsJob_Directive? = nil,
        createdAt: Int,
        updatedAt: Int,
        workflow: WebhookEditCaptionsJob_Workflow,
        parameters: WebhookEditCaptionsJob_Parameters,
        status: WebhookEditCaptionsJob_Status,
        outputs: WebhookEditCaptionsJob_Outputs? = nil,
        errors: [WebhookEditCaptionsJob_Errors]? = nil,
        resources: WebhookEditCaptionsJob_Resources? = nil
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
