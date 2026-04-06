pipeline {
    agent any

    environment {
        AWS_REGION = 'ap-south-1'
        STACK_NAME = 'campaign-mailer-dev'
        GO_VERSION = '1.21'
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Setup Go') {
            steps {
                sh 'go version'
                sh 'go mod download'
            }
        }

        stage('Test') {
            steps {
                sh 'go test ./... -v'
            }
        }

        stage('Build Lambda Binaries') {
            steps {
                sh '''
                    echo "Building orchestrator Lambda binary..."
                    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap ./cmd/campaign/lambda/main.go

                    echo "Building worker Lambda binary..."
                    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o cmd/worker/bootstrap ./cmd/worker/lambda/main.go
                '''
            }
        }

        stage('Deploy to AWS Lambda') {
            steps {
                withAWS(region: "${AWS_REGION}", credentials: 'aws-credentials') {
                    sh '''
                        echo "Deploying to AWS Lambda using SAM..."
                        sam deploy \
                            --stack-name ${STACK_NAME} \
                            --parameter-overrides Environment=dev \
                            --capabilities CAPABILITY_IAM \
                            --region ${AWS_REGION} \
                            --no-confirm-changeset
                    '''
                }
            }
        }
    }

    post {
        success {
            echo 'Deployment successful!'
        }
        failure {
            echo 'Deployment failed!'
        }
    }
}