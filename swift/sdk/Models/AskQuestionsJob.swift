import Foundation

public struct AskQuestionsJob: Codable {
    public let id: String
    public let passthrough: String?
    public let unitsConsumed: Int
    public let directive: JobDirectiveContext?
    public let createdAt: Int
    public let updatedAt: Int
    public let workflow: AskQuestionsJob_Workflow
    public let parameters: AskQuestionsJobParameters
    public let status: JobStatus
    public let outputs: AskQuestionsJobOutputs?
    public let errors: [JobError]?
    public let resources: Resources?

    public init(
        id: String,
        passthrough: String? = nil,
        unitsConsumed: Int,
        directive: JobDirectiveContext? = nil,
        createdAt: Int,
        updatedAt: Int,
        workflow: AskQuestionsJob_Workflow,
        parameters: AskQuestionsJobParameters,
        status: JobStatus,
        outputs: AskQuestionsJobOutputs? = nil,
        errors: [JobError]? = nil,
        resources: Resources? = nil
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
