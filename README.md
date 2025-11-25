To run this from your local device or server, you need to initialize the aws cli

For 64 bit linux machines, run the following command. If you're running on a different operating system, please see [this link](https://aws.amazon.com/cli/) for instructions on installation.

```bash
curl "https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip" -o "awscliv2.zip"
unzip awscliv2.zip
sudo ./aws/install
```

You can run the following command to confirm the instalation

`aws --version`

Next, you need to run the command below. This will prompt you to enter information about your aws account. You will need your AWS Access Key ID, AWS Secret Access Key, Default region name, and Default output format (for this one just use `json`). Additionally, you need to make sure that the IAM user you are setting up on the aws cli has permissioning to access S3. This can be done on the AWS console under IAM.

`aws configure` 

To confirm that everything worked correctly, run the following command. This will show us the S3 buckets your aws account has access to. 

`aws s3 ls`

From here, we need to enter the name of the s3 bucket we would like to make a copy of into the .env
This is important because the program needs to know which S3 bucket it is copying over. Please see `.env.sample` you may put the name of the bucket in this file, just remove the `.sample` from the filename before running the script. Alternatively, you can run the following command,

`export S3_BUCKET="<my-s3-bucket-name>"`

Now that we have everything set up, you may run the script using the command below,

`go run .`

The program will write all of the s3 files into the assets directory. 
