import Foundation

public protocol AskQuestionsAPI {
    /// POST /robots/v0/jobs/ask-questions
    func createAskQuestionsJob(
        body: CreateAskQuestionsJobRequest,
        options: RequestOptions
    ) async throws -> AskQuestionsJobResponse

    /// POST /robots/v0/jobs/ask-questions
    func createAskQuestionsJobWithResponse(
        body: CreateAskQuestionsJobRequest,
        options: RequestOptions
    ) async throws -> (AskQuestionsJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/ask-questions/{JOB_ID}
    func getAskQuestionsJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> AskQuestionsJobResponse

    /// GET /robots/v0/jobs/ask-questions/{JOB_ID}
    func getAskQuestionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (AskQuestionsJobResponse, HTTPURLResponse)
}
